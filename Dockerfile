# --- Stage 1: Build the React Frontend ---
FROM node:23-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ .
RUN npm run build

# --- Stage 2: Build the Go Backend ---
FROM golang:1.26-alpine AS backend-builder
# go-sqlite3 requires cgo and a C compiler
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
# Compile as a completely static binary so it runs in a scratch/alpine container
RUN CGO_ENABLED=1 GOOS=linux go build -a -ldflags '-linkmode external -extldflags "-static"' -o minilink main.go

# --- Stage 3: The Final Tiny Image ---
FROM alpine:latest
WORKDIR /app

# Copy the compiled Go binary
COPY --from=backend-builder /app/minilink .
# Copy the compiled Vite dist folder
COPY --from=frontend-builder /app/dist ./dist

# Expose the port
EXPOSE 8080

# Run the app
CMD ["./minilink"]