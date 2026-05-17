package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"golang.org/x/crypto/bcrypt"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Link struct {
	Code    string `json:"code"`
	Target  string `json:"target"`
	IsProxy bool   `json:"is_proxy"`
}

func main() {
	// Ensure the data directory exists so Docker volumes map cleanly
	os.MkdirAll("./data", 0755)

	var err error
	db, err = sql.Open("sqlite3", "./data/data.db") // Moved inside /data folder
	if err != nil { log.Fatal(err) }

	db.Exec(`CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, username TEXT UNIQUE, pass TEXT, is_admin INT);`)
	db.Exec(`CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, username TEXT, is_admin INT);`)
	db.Exec(`CREATE TABLE IF NOT EXISTS links (code TEXT PRIMARY KEY, target TEXT, is_proxy INT);`)

	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		// Read password from Env, default to "admin" if empty
		adminPass := os.Getenv("ADMIN_PASSWORD")
		if adminPass == "" { adminPass = "admin" }

		hash, _ := bcrypt.GenerateFromPassword([]byte(adminPass), 10)
		db.Exec("INSERT INTO users (username, pass, is_admin) VALUES (?, ?, 1)", "admin", string(hash))
		log.Println("Created default admin account.")
	}

	mux := http.NewServeMux()

	// API Endpoints
	mux.HandleFunc("POST /api/login", loginHandler)
	mux.HandleFunc("POST /api/users", authMiddleware(true, createUserHandler))
	mux.HandleFunc("POST /api/links", authMiddleware(false, createLinkHandler))

	// Resolver Endpoint
	mux.HandleFunc("GET /{code}", resolveHandler)

	// Serve the compiled Vite Frontend
	mux.Handle("/", http.FileServer(http.Dir("./dist")))

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", cors(mux)))
}

func resolveHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	var target string
	var isProxy int
	err := db.QueryRow("SELECT target, is_proxy FROM links WHERE code = ?", code).Scan(&target, &isProxy)

	if err != nil {
		// If the code isn't in the DB, it might be a frontend asset (like favicon.ico)
		http.ServeFile(w, r, filepath.Join("./dist", code))
		return
	}

	if isProxy == 1 {
		resp, err := http.Get(target)
		if err != nil { http.Error(w, "Proxy failed", 502); return }
		defer resp.Body.Close()
		for k, v := range resp.Header { w.Header()[k] = v }
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	} else {
		http.Redirect(w, r, target, http.StatusFound)
	}
}

// --- Handlers ---

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct { Username, Password string }
	json.NewDecoder(r.Body).Decode(&req)

	var hash string
	var isAdmin int
	err := db.QueryRow("SELECT pass, is_admin FROM users WHERE username = ?", req.Username).Scan(&hash, &isAdmin)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	b := make([]byte, 32)
	rand.Read(b)
	token := base64.URLEncoding.EncodeToString(b)
	db.Exec("INSERT INTO sessions (token, username, is_admin) VALUES (?, ?, ?)", token, req.Username, isAdmin)

	http.SetCookie(w, &http.Cookie{Name: "session", Value: token, Path: "/"})
	json.NewEncoder(w).Encode(map[string]any{"username": req.Username, "is_admin": isAdmin == 1})
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var req struct { Username, Password string }
	json.NewDecoder(r.Body).Decode(&req)
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	_, err := db.Exec("INSERT INTO users (username, pass, is_admin) VALUES (?, ?, 0)", req.Username, string(hash))
	if err != nil { http.Error(w, "User exists", 400); return }
	w.WriteHeader(201)
}

func createLinkHandler(w http.ResponseWriter, r *http.Request) {
	var l Link
	json.NewDecoder(r.Body).Decode(&l)
	
	b := make([]byte, 4)
	rand.Read(b)
	l.Code = base64.URLEncoding.EncodeToString(b)[:6] // 6 char shortcode

	db.Exec("INSERT INTO links (code, target, is_proxy) VALUES (?, ?, ?)", l.Code, l.Target, l.IsProxy)
	json.NewEncoder(w).Encode(l)
}

func resolveHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	var target string
	var isProxy int
	err := db.QueryRow("SELECT target, is_proxy FROM links WHERE code = ?", code).Scan(&target, &isProxy)
	if err != nil { http.NotFound(w, r); return }

	if isProxy == 1 {
		resp, err := http.Get(target)
		if err != nil { http.Error(w, "Proxy failed", 502); return }
		defer resp.Body.Close()
		for k, v := range resp.Header { w.Header()[k] = v }
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	} else {
		http.Redirect(w, r, target, http.StatusFound)
	}
}

// --- Middleware ---

func authMiddleware(requireAdmin bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil { http.Error(w, "Unauthorized", 401); return }

		var isAdmin int
		err = db.QueryRow("SELECT is_admin FROM sessions WHERE token = ?", cookie.Value).Scan(&isAdmin)
		if err != nil || (requireAdmin && isAdmin == 0) {
			http.Error(w, "Forbidden", 403); return
		}
		next(w, r)
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173") // Vite default
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" { return }
		next.ServeHTTP(w, r)
	})
}
