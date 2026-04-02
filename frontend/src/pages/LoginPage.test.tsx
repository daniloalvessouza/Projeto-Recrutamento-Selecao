import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { LoginPage } from './LoginPage';

const { mockNavigate, mockLogin } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockLogin: vi.fn(),
}));

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom');
  return {
    ...actual,
    useNavigate: () => mockNavigate,
  };
});

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({
    login: mockLogin,
  }),
}));

describe('LoginPage', () => {
  beforeEach(() => {
    mockLogin.mockReset();
    mockNavigate.mockReset();
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it('updates password rules and toggles password visibility', async () => {
    const user = userEvent.setup();

    render(
      <MemoryRouter>
        <LoginPage />
      </MemoryRouter>,
    );

    const passwordInput = screen.getByTitle(/A senha deve ter entre 6 e 64 caracteres/i);
    expect(passwordInput).toHaveAttribute('type', 'password');

    await user.type(passwordInput, 'Senha123');

    expect(screen.getByText(/Entre 6 e 64 caracteres/i)).toHaveClass('met');
    expect(screen.getByText(/Pelo menos 1 letra/i)).toHaveClass('met');
    expect(screen.getByText(/Pelo menos 1 número/i)).toHaveClass('met');

    await user.click(screen.getByRole('button', { name: 'Mostrar senha' }));
    expect(passwordInput).toHaveAttribute('type', 'text');
    expect(screen.getByRole('button', { name: 'Ocultar senha' })).toBeInTheDocument();
  });

  it('submits credentials and redirects after successful login', async () => {
    const user = userEvent.setup();
    mockLogin.mockResolvedValue(undefined);

    render(
      <MemoryRouter>
        <LoginPage />
      </MemoryRouter>,
    );

    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'user@mail.com');
    await user.type(screen.getByTitle(/A senha deve ter entre 6 e 64 caracteres/i), 'Senha123');
    await user.click(screen.getByRole('button', { name: 'Entrar' }));

    await waitFor(() => {
      expect(mockLogin).toHaveBeenCalledWith({
        email: 'user@mail.com',
        password: 'Senha123',
      });
      expect(mockNavigate).toHaveBeenCalledWith('/', { replace: true });
    });
  });
});
