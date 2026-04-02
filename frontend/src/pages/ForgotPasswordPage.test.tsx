import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { ForgotPasswordPage } from './ForgotPasswordPage';

const { mockNavigate, mockForgotPassword, mockResetPassword } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockForgotPassword: vi.fn(),
  mockResetPassword: vi.fn(),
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
    forgotPassword: mockForgotPassword,
    resetPassword: mockResetPassword,
  }),
}));

describe('ForgotPasswordPage', () => {
  beforeEach(() => {
    mockNavigate.mockReset();
    mockForgotPassword.mockReset();
    mockResetPassword.mockReset();
  });

  it('sends code and renders reset form', async () => {
    const user = userEvent.setup();
    mockForgotPassword.mockResolvedValue({ message: 'Código enviado.', debugCode: '123456' });

    render(
      <MemoryRouter>
        <ForgotPasswordPage />
      </MemoryRouter>,
    );

    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'person@mail.com');
    await user.click(screen.getByRole('button', { name: 'Enviar código' }));

    await waitFor(() => {
      expect(mockForgotPassword).toHaveBeenCalledWith({ email: 'person@mail.com' });
    });

    expect(await screen.findByLabelText('Código de recuperação')).toBeInTheDocument();
    expect(screen.getByText(/123456/)).toBeInTheDocument();
  });

  it('resets password with numeric code', async () => {
    const user = userEvent.setup();
    mockForgotPassword.mockResolvedValue({ message: 'Código enviado.', debugCode: '123456' });
    mockResetPassword.mockResolvedValue({ message: 'Senha redefinida.' });

    render(
      <MemoryRouter>
        <ForgotPasswordPage />
      </MemoryRouter>,
    );

    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'person@mail.com');
    await user.click(screen.getByRole('button', { name: 'Enviar código' }));

    const codeInput = await screen.findByLabelText('Código de recuperação');
    await user.type(codeInput, '12a34b567');
    expect(codeInput).toHaveValue('123456');

    await user.type(screen.getByTitle(/A senha deve ter entre 6 e 64 caracteres/i), 'NovaSenha1');
    await user.click(screen.getByRole('button', { name: 'Redefinir senha' }));

    await waitFor(() => {
      expect(mockResetPassword).toHaveBeenCalledWith({
        email: 'person@mail.com',
        code: '123456',
        newPassword: 'NovaSenha1',
      });
    });

    expect(screen.getByText('Senha redefinida.')).toBeInTheDocument();
  });
});
