import { useEffect, useRef } from 'react';
import { api } from '../services/api';

const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID || '';

export default function AuthScreen({ onLogin }) {
  const tokenClientRef = useRef(null);

  useEffect(() => {
    if (!GOOGLE_CLIENT_ID) {
      console.warn('VITE_GOOGLE_CLIENT_ID not set');
      return;
    }

    const initGoogle = () => {
      if (typeof google === 'undefined' || !google.accounts) return;

      tokenClientRef.current = google.accounts.oauth2.initTokenClient({
        client_id: GOOGLE_CLIENT_ID,
        scope: 'openid email profile https://www.googleapis.com/auth/drive.readonly',
        callback: handleGoogleResponse,
      });
    };

    if (typeof google !== 'undefined' && google.accounts) {
      initGoogle();
    } else {
      window.addEventListener('load', initGoogle);
      return () => window.removeEventListener('load', initGoogle);
    }
  }, []);

  const handleGoogleResponse = async (response) => {
    if (response.error) {
      console.error('Google auth error:', response.error);
      return;
    }

    try {
      const res = await api('POST', '/auth/google', {
        id_token: response.access_token,
        access_token: response.access_token,
      });

      onLogin(res.user, res.token);
    } catch (err) {
      console.error('Auth failed:', err);
      alert('Authentication failed. Please try again.');
    }
  };

  const handleSignIn = () => {
    if (tokenClientRef.current) {
      tokenClientRef.current.requestAccessToken();
    } else {
      console.error('Google auth not initialized. Check VITE_GOOGLE_CLIENT_ID.');
    }
  };

  return (
    <div className="auth-screen">
      <h1>CourseVault</h1>
      <p>Turn your Google Drive into a personal course platform. Sign in to get started.</p>
      <button className="google-btn" onClick={handleSignIn}>
        <svg viewBox="0 0 24 24">
          <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1Z" />
          <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23Z" />
          <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18A10.96 10.96 0 0 0 1 12c0 1.77.42 3.45 1.18 4.93l3.66-2.84Z" />
          <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53Z" />
        </svg>
        Sign in with Google
      </button>
    </div>
  );
}
