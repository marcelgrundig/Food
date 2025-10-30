// AuthContext.tsx
import { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { getAuthenticationStatus } from './auth';
import api from './api';

interface AuthContextType {
  isAuth: boolean | null;
  user: any | null;
  checkAuth: () => Promise<void>;
  login: (credentials: { email: string; password: string }) => Promise<void>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider = ({ children }: { children: ReactNode }) => {

  const [isAuth, setIsAuth] = useState<boolean | null>(null);
  const [user, setUser] = useState<any | null>(null);

  const checkAuth = async () => {
    try {
      const { isAuthenticated, user } = await getAuthenticationStatus();
      setIsAuth(isAuthenticated);
      setUser(user || null); // Set user data if available
    } catch (error) {
      console.error('Error during auth check:', error);
      setIsAuth(false);
      setUser(null);
    }
  };

  const login = async (credentials: { email: string; password: string }) => {
    const headers = { 'Content-Type': 'application/json' };
    try {
      await api.post(
        '/auth/login',
        credentials,
        { headers },
      );
      await checkAuth();
    } catch (error) {
      console.log('Fehler bei der Authentifizierung:');
      console.log(error);
    }
  };

  const logout = async () => {
    try {
      const response = await api.post('/auth/logout', {}, { withCredentials: true });

      if (response.status === 200) {
        setIsAuth(false);
      } else {
        console.error('Logout failed');
      }
    } catch (error) {
      console.error('Error during logout:', error);
    }
  };

  useEffect(() => {
    checkAuth();
  }, []);

  return (
    <AuthContext.Provider value={{ isAuth, user, checkAuth, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = (): AuthContextType => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
