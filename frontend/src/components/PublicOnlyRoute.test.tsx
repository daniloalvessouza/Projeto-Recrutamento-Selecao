import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { PublicOnlyRoute } from './PublicOnlyRoute';

const { mockUseAuth } = vi.hoisted(() => ({
  mockUseAuth: vi.fn(),
}));

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

function renderPublic(initialPath = '/login') {
  return render(
    <MemoryRouter initialEntries={[initialPath]}>
      <Routes>
        <Route path="/" element={<div>Página Inicial</div>} />
        <Route
          path="/login"
          element={
            <PublicOnlyRoute>
              <div>Formulário público</div>
            </PublicOnlyRoute>
          }
        />
      </Routes>
    </MemoryRouter>,
  );
}

describe('PublicOnlyRoute', () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
  });

  it('shows loading message while session is loading', () => {
    mockUseAuth.mockReturnValue({
      isAuthenticated: false,
      isLoading: true,
    });

    renderPublic();

    expect(screen.getByText('Carregando sessão...')).toBeInTheDocument();
  });

  it('redirects authenticated users to home', () => {
    mockUseAuth.mockReturnValue({
      isAuthenticated: true,
      isLoading: false,
    });

    renderPublic();

    expect(screen.getByText('Página Inicial')).toBeInTheDocument();
  });

  it('renders children for unauthenticated users', () => {
    mockUseAuth.mockReturnValue({
      isAuthenticated: false,
      isLoading: false,
    });

    renderPublic();

    expect(screen.getByText('Formulário público')).toBeInTheDocument();
  });
});
