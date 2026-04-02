import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { AuthProvider, useAuth } from './AuthContext';
import type { AuthResponse, User } from '../types';

const { mockApi } = vi.hoisted(() => ({
  mockApi: {
    get: vi.fn(),
    post: vi.fn(),
  },
}));

vi.mock('../lib/api', () => ({
  api: mockApi,
}));

function AuthConsumer() {
  const { user, isAuthenticated, isLoading, login, logout } = useAuth();

  return (
    <div>
      <span data-testid="loading">{isLoading ? 'loading' : 'ready'}</span>
      <span data-testid="auth">{isAuthenticated ? 'yes' : 'no'}</span>
      <span data-testid="email">{user?.email ?? 'anonymous'}</span>
      <button type="button" onClick={() => void login({ email: 'person@mail.com', password: 'Senha123' })}>
        login
      </button>
      <button type="button" onClick={() => void logout()}>
        logout
      </button>
    </div>
  );
}

const restoredUser: User = {
  id: 1,
  email: 'restored@mail.com',
  role: 'candidate',
  createdAt: '2026-04-02T00:00:00Z',
};

const loggedUser: User = {
  id: 2,
  email: 'person@mail.com',
  role: 'recruiter',
  createdAt: '2026-04-02T00:00:00Z',
};

describe('AuthContext', () => {
  beforeEach(() => {
    mockApi.get.mockReset();
    mockApi.post.mockReset();
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it('restores session on mount when /auth/me succeeds', async () => {
    mockApi.get.mockResolvedValue({ data: { user: restoredUser } });

    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );

    await waitFor(() => {
      expect(screen.getByTestId('loading')).toHaveTextContent('ready');
      expect(screen.getByTestId('auth')).toHaveTextContent('yes');
      expect(screen.getByTestId('email')).toHaveTextContent('restored@mail.com');
    });

    expect(mockApi.get).toHaveBeenCalledWith('/auth/me');
  });

  it('logs in and logs out updating auth state', async () => {
    const user = userEvent.setup();
    mockApi.get.mockRejectedValue(new Error('no session'));
    mockApi.post
      .mockResolvedValueOnce({ data: { user: loggedUser } satisfies AuthResponse })
      .mockResolvedValueOnce({ data: {} });

    render(
      <AuthProvider>
        <AuthConsumer />
      </AuthProvider>,
    );

    await waitFor(() => {
      expect(screen.getByTestId('loading')).toHaveTextContent('ready');
      expect(screen.getByTestId('auth')).toHaveTextContent('no');
    });

    await user.click(screen.getByRole('button', { name: 'login' }));

    await waitFor(() => {
      expect(screen.getByTestId('auth')).toHaveTextContent('yes');
      expect(screen.getByTestId('email')).toHaveTextContent('person@mail.com');
    });

    expect(mockApi.post).toHaveBeenNthCalledWith(1, '/auth/login', {
      email: 'person@mail.com',
      password: 'Senha123',
    });

    await user.click(screen.getByRole('button', { name: 'logout' }));

    await waitFor(() => {
      expect(screen.getByTestId('auth')).toHaveTextContent('no');
      expect(screen.getByTestId('email')).toHaveTextContent('anonymous');
    });

    expect(mockApi.post).toHaveBeenNthCalledWith(2, '/auth/logout');
  });
});
