import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { RegisterPage } from './RegisterPage';

const { mockNavigate, mockRegister, mockVerifyEmail, mockResendVerificationCode } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockRegister: vi.fn(),
  mockVerifyEmail: vi.fn(),
  mockResendVerificationCode: vi.fn(),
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
    register: mockRegister,
    verifyEmail: mockVerifyEmail,
    resendVerificationCode: mockResendVerificationCode,
  }),
}));

describe('RegisterPage', () => {
  beforeEach(() => {
    mockNavigate.mockReset();
    mockRegister.mockReset();
    mockVerifyEmail.mockReset();
    mockResendVerificationCode.mockReset();
  });

  afterEach(() => {
    vi.clearAllMocks();
    vi.restoreAllMocks();
  });

  it('submits registration with selected role and shows verification step', async () => {
    const user = userEvent.setup();
    mockRegister.mockResolvedValue({
      email: 'new.user@mail.com',
      message: 'Conta criada com sucesso.',
      debugCode: '123456',
    });

    render(
      <MemoryRouter>
        <RegisterPage />
      </MemoryRouter>,
    );

    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'new.user@mail.com');
    await user.selectOptions(screen.getByLabelText('Tipo de conta'), 'recruiter');
    await user.type(screen.getByTitle(/A senha deve ter entre 6 e 64 caracteres/i), 'Senha123');
    await user.click(screen.getByRole('button', { name: 'Criar conta' }));

    await waitFor(() => {
      expect(mockRegister).toHaveBeenCalledWith({
        email: 'new.user@mail.com',
        password: 'Senha123',
        role: 'recruiter',
      });
    });

    expect(await screen.findByText(/Conta criada para/i)).toBeInTheDocument();
    expect(screen.getByText(/123456/)).toBeInTheDocument();
  });

  it('sanitizes verification code, resends it and redirects after validation', async () => {
    const user = userEvent.setup();

    mockRegister.mockResolvedValue({
      email: 'candidate@mail.com',
      message: 'Conta criada com sucesso.',
      debugCode: '111111',
    });
    mockResendVerificationCode.mockResolvedValue({
      email: 'candidate@mail.com',
      message: 'Código reenviado.',
      debugCode: '222222',
    });
    mockVerifyEmail.mockResolvedValue({ message: 'E-mail validado.' });

    render(
      <MemoryRouter>
        <RegisterPage />
      </MemoryRouter>,
    );

    await user.type(screen.getByRole('textbox', { name: 'E-mail' }), 'candidate@mail.com');
    await user.type(screen.getByTitle(/A senha deve ter entre 6 e 64 caracteres/i), 'Senha123');
    await user.click(screen.getByRole('button', { name: 'Criar conta' }));

    const verificationInput = await screen.findByLabelText('Código de verificação');
    await user.type(verificationInput, '12a34b567');
    expect(verificationInput).toHaveValue('123456');

    await user.click(screen.getByRole('button', { name: 'Reenviar código' }));
    await waitFor(() => {
      expect(mockResendVerificationCode).toHaveBeenCalledWith({ email: 'candidate@mail.com' });
    });
    expect(screen.getByText(/222222/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Validar código' }));

    await waitFor(() => {
      expect(mockVerifyEmail).toHaveBeenCalledWith({
        email: 'candidate@mail.com',
        code: '123456',
      });
    });

    expect(screen.getByText('E-mail validado.')).toBeInTheDocument();
  });
});
