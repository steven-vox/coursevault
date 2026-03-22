const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

const TOKEN_KEY = 'coursevault_token';
const USER_KEY = 'coursevault_user';

let token = null;

// Restore token from localStorage on module load
try {
  const savedToken = localStorage.getItem(TOKEN_KEY);
  if (savedToken) {
    token = savedToken;
  }
} catch (e) {
  // localStorage unavailable
}

export function setToken(t) {
  token = t;
  try {
    localStorage.setItem(TOKEN_KEY, t);
  } catch (e) {
    // localStorage unavailable
  }
}

export function getToken() {
  return token;
}

export function clearToken() {
  token = null;
  try {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
  } catch (e) {
    // localStorage unavailable
  }
}

export function saveUser(user) {
  try {
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  } catch (e) {
    // localStorage unavailable
  }
}

export function loadUser() {
  try {
    const saved = localStorage.getItem(USER_KEY);
    return saved ? JSON.parse(saved) : null;
  } catch (e) {
    return null;
  }
}

export function streamURL(fileId, accountId) {
  return `${API_BASE}/stream/${fileId}?account_id=${accountId}&token=${token}`;
}

export async function api(method, path, body = null) {
  const opts = {
    method,
    headers: { 'Content-Type': 'application/json' },
  };

  if (token) {
    opts.headers['Authorization'] = `Bearer ${token}`;
  }

  if (body) {
    opts.body = JSON.stringify(body);
  }

  const res = await fetch(`${API_BASE}${path}`, opts);
  const data = await res.json();

  if (!res.ok) {
    throw new Error(data.error || `API error ${res.status}`);
  }

  return data;
}
