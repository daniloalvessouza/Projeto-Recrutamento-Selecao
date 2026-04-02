import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';

import { api } from '../lib/api';
import type { AuthResponse, RegisterResponse, User } from '../types';

type Credentials = {
  email: string;
  password: string;
};

type RegisterCredentials = Credentials & {
  role: 'recruiter' | 'candidate';
};

type VerifyEmailPayload = {
  email: string;
  code: string;
};

type ResendVerificationPayload = {
  email: string;
};

type ForgotPasswordPayload = {
  email: string;
};

type ResetPasswordPayload = {
  email: string;
  code: string;
  newPassword: string;
};

type AuthContextValue = {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (credentials: Credentials) => Promise<void>;
  register: (credentials: RegisterCredentials) => Promise<RegisterResponse>;
  verifyEmail: (payload: VerifyEmailPayload) => Promise<{ message: string }>;
  resendVerificationCode: (payload: ResendVerificationPayload) => Promise<RegisterResponse>;
  forgotPassword: (payload: ForgotPasswordPayload) => Promise<RegisterResponse>;
  resetPassword: (payload: ResetPasswordPayload) => Promise<{ message: string }>;
  logout: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const restoreSession = async () => {
      try {
        const response = await api.get<{ user: User }>('/auth/me');
        setUser(response.data.user);
      } catch {
        setUser(null);
      } finally {
        setIsLoading(false);
      }
    };

    void restoreSession();
  }, []);

  const handleAuthSuccess = (data: AuthResponse) => {
    setUser(data.user);
  };

  const login = useCallback(async (credentials: Credentials) => {
    const response = await api.post<AuthResponse>('/auth/login', credentials);
    handleAuthSuccess(response.data);
  }, []);

  const register = useCallback(async (credentials: RegisterCredentials) => {
    const response = await api.post<RegisterResponse>('/auth/register', credentials);
    return response.data;
  }, []);

  const verifyEmail = useCallback(async (payload: VerifyEmailPayload) => {
    const response = await api.post<{ message: string }>('/auth/verify-email', payload);
    return response.data;
  }, []);

  const resendVerificationCode = useCallback(async (payload: ResendVerificationPayload) => {
    const response = await api.post<RegisterResponse>('/auth/resend-verification', payload);
    return response.data;
  }, []);

  const forgotPassword = useCallback(async (payload: ForgotPasswordPayload) => {
    const response = await api.post<RegisterResponse>('/auth/forgot-password', payload);
    return response.data;
  }, []);

  const resetPassword = useCallback(async (payload: ResetPasswordPayload) => {
    const response = await api.post<{ message: string }>('/auth/reset-password', payload);
    return response.data;
  }, []);

  const logout = useCallback(async () => {
    await api.post('/auth/logout');
    setUser(null);
  }, []);

  const value = useMemo(
    () => ({
      user,
      isAuthenticated: Boolean(user),
      isLoading,
      login,
      register,
      verifyEmail,
      resendVerificationCode,
      forgotPassword,
      resetPassword,
      logout,
    }),
    [forgotPassword, isLoading, login, logout, register, resendVerificationCode, resetPassword, user, verifyEmail],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth deve ser usado dentro de AuthProvider');
  }

  return context;
}