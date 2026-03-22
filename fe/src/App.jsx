import { useState, useEffect, useCallback } from 'react';
import { setToken, clearToken, getToken, saveUser, loadUser } from './services/api';
import AuthScreen from './components/AuthScreen';
import AppLayout from './components/AppLayout';

export default function App() {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  // Restore session from localStorage on mount
  useEffect(() => {
    const savedToken = getToken();
    const savedUser = loadUser();
    if (savedToken && savedUser) {
      setUser(savedUser);
    }
    setLoading(false);
  }, []);

  const handleLogin = useCallback((userData, jwt) => {
    setToken(jwt);
    saveUser(userData);
    setUser(userData);
  }, []);

  const handleLogout = useCallback(() => {
    clearToken();
    setUser(null);
  }, []);

  if (loading) {
    return (
      <div className="auth-screen">
        <div className="loading"><div className="spinner" /> Loading…</div>
      </div>
    );
  }

  if (!user) {
    return <AuthScreen onLogin={handleLogin} />;
  }

  return <AppLayout user={user} onLogout={handleLogout} />;
}
