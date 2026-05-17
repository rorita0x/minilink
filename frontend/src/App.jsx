import { useState } from 'react';
import './App.css';

const API_URL = '/api';
const BASE_URL = window.location.origin + '/';

export default function App() {
  const [user, setUser] = useState(null);
  const [target, setTarget] = useState('');
  const [isProxy, setIsProxy] = useState(false);
  const [result, setResult] = useState(null);


  const login = async (e) => {
    e.preventDefault();
    const res = await fetch(`${API_URL}/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: e.target.username.value, password: e.target.password.value }),
      credentials: 'include'
    });
    if (res.ok) setUser(await res.json());
    else alert('Login failed');
  };

  const createLink = async (e) => {
    e.preventDefault();
    const res = await fetch(`${API_URL}/links`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ target, is_proxy: isProxy }),
      credentials: 'include'
    });
    if (res.ok) setResult(await res.json());
  };

  const createUser = async (e) => {
    e.preventDefault();
    const res = await fetch(`${API_URL}/users`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: e.target.newuser.value, password: e.target.newpass.value }),
      credentials: 'include'
    });
    alert(res.ok ? 'User created!' : 'Failed to create user');
  };

  if (!user) {
    return (
        <div className="min-h-screen bg-gray-100 flex items-center justify-center">
          <form onSubmit={login} className="bg-white p-8 rounded shadow-md w-96 flex flex-col gap-4">
            <h2 className="text-2xl font-bold text-center">MiniLink Login</h2>
            <input name="username" placeholder="Username" className="border p-2 rounded" required />
            <input name="password" type="password" placeholder="Password" className="border p-2 rounded" required />
            <button className="bg-blue-600 text-white p-2 rounded hover:bg-blue-700">Login</button>
          </form>
        </div>
    );
  }

  return (
      <div className="min-h-screen bg-gray-100 p-8">
        <div className="max-w-2xl mx-auto space-y-8">

          {/* URL / Proxy Creator */}
          <div className="bg-white p-6 rounded shadow-md">
            <h2 className="text-xl font-bold mb-4">Create Link / Proxy</h2>
            <form onSubmit={createLink} className="flex flex-col gap-4">
              <input
                  type="url"
                  placeholder="https://example.com/image.png"
                  className="border p-2 rounded w-full"
                  value={target}
                  onChange={(e) => setTarget(e.target.value)}
                  required
              />
              <label className="flex items-center gap-2 cursor-pointer">
                <input type="checkbox" checked={isProxy} onChange={(e) => setIsProxy(e.target.checked)} />
                Proxy this media file (Rehost) instead of redirecting
              </label>
              <button className="bg-blue-600 text-white p-2 rounded hover:bg-blue-700 w-full">Generate</button>
            </form>

            {result && (
                <div className="mt-4 p-4 bg-green-50 border border-green-200 rounded text-center">
                  <p className="text-sm text-gray-600 mb-1">Your short URL:</p>
                  <a href={BASE_URL + result.code} target="_blank" className="font-mono text-blue-600 font-bold text-lg">
                    {BASE_URL + result.code}
                  </a>
                  <p className="text-xs text-gray-400 mt-2">Mode: {result.is_proxy ? 'Media Proxy' : 'Redirect'}</p>
                </div>
            )}
          </div>

          {/* Admin Panel */}
          {user.is_admin && (
              <div className="bg-white p-6 rounded shadow-md border-l-4 border-red-500">
                <h2 className="text-xl font-bold mb-4 text-red-600">Admin: Create User</h2>
                <form onSubmit={createUser} className="flex gap-4">
                  <input name="newuser" placeholder="Username" className="border p-2 rounded flex-1" required />
                  <input name="newpass" type="password" placeholder="Password" className="border p-2 rounded flex-1" required />
                  <button className="bg-red-600 text-white px-4 rounded hover:bg-red-700">Create</button>
                </form>
              </div>
          )}

        </div>
      </div>
  );
}