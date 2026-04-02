import { AxiosError } from 'axios';
import { FormEvent, useState } from 'react';
import { useNavigate } from 'react-router-dom';

import { AuthShell } from '../components/AuthShell';
import { useAuth } from '../contexts/AuthContext';

const EMAIL_REGEX_PATTERN = "^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}$";
const PASSWORD_REGEX_PATTERN = "^(?=.*[A-Za-z])(?=.*\\d).{6,64}$";

export function ForgotPasswordPage() {
  const navigate = useNavigate();
  const { forgotPassword, resetPassword } = useAuth();

  const [email, setEmail] = useState('');
  const [code, setCode] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [debugCode, setDebugCode] = useState('');
  const [isCodeSent, setIsCodeSent] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [feedback, setFeedback] = useState('');

  const hasValidLength = newPassword.length >= 6 && newPassword.length <= 64;
  const hasLetter = /[A-Za-z]/.test(newPassword);
  const hasNumber = /\d/.test(newPassword);

  const requestResetCode = async () => {
    setError('');
    setFeedback('');
    setIsSubmitting(true);

    try {
      const response = await forgotPassword({ email });
      setFeedback(response.message);
      setDebugCode(response.debugCode ?? '');
      setIsCodeSent(true);
    } catch (err) {
      const message =
        err instanceof AxiosError
          ? err.response?.data?.error ?? 'Não foi possível solicitar o código.'
          : 'Não foi possível solicitar o código.';
      setError(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleSendCode = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    await requestResetCode();
  };

  const handleResendCode = async () => {
    await requestResetCode();
  };

  const handleResetPassword = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    setFeedback('');
    setIsSubmitting(true);

    try {
      const response = await resetPassword({ email, code, newPassword });
      setFeedback(response.message);
      setTimeout(() => {
        navigate('/login', { replace: true });
      }, 900);
    } catch (err) {
      const message =
        err instanceof AxiosError
          ? err.response?.data?.error ?? 'Não foi possível redefinir a senha.'
          : 'Não foi possível redefinir a senha.';
      setError(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <AuthShell
      title="Recuperar senha"
      subtitle="Solicite um código por e-mail e defina uma nova senha para entrar na plataforma."
      alternateLabel="Lembrou sua senha?"
      alternateHref="/login"
      alternateText="Voltar ao login"
    >
      {!isCodeSent ? (
        <form className="form" onSubmit={handleSendCode}>
          <label>
            <span>E-mail</span>
            <input
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              pattern={EMAIL_REGEX_PATTERN}
              title="Digite um e-mail válido. Exemplo: nome@dominio.com"
              required
            />
          </label>
          {feedback ? <div className="alert success">{feedback}</div> : null}
          {error ? <div className="alert error">{error}</div> : null}
          <button className="primary-button" type="submit" disabled={isSubmitting}>
            {isSubmitting ? 'Enviando código...' : 'Enviar código'}
          </button>
        </form>
      ) : (
        <form className="form" onSubmit={handleResetPassword}>
          <div className="alert success">
            Digite o código enviado para <strong>{email}</strong> e escolha a nova senha.
          </div>
          {debugCode ? (
            <div className="alert success">
              Código (modo debug): <strong>{debugCode}</strong>
            </div>
          ) : null}
          <label>
            <span>Código de recuperação</span>
            <input
              type="text"
              inputMode="numeric"
              autoComplete="one-time-code"
              value={code}
              onChange={(event) => setCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
              pattern="^\d{6}$"
              title="Digite o código de 6 dígitos"
              placeholder="000000"
              required
            />
          </label>
          <label>
            <span>Nova senha</span>
            <div className="password-input-wrap">
              <input
                type={showPassword ? 'text' : 'password'}
                value={newPassword}
                onChange={(event) => setNewPassword(event.target.value)}
                pattern={PASSWORD_REGEX_PATTERN}
                title="A senha deve ter entre 6 e 64 caracteres, com pelo menos uma letra e um número."
                minLength={6}
                required
              />
              <button
                className="password-toggle"
                type="button"
                onClick={() => setShowPassword((current) => !current)}
                aria-label={showPassword ? 'Ocultar senha' : 'Mostrar senha'}
              >
                {showPassword ? '🙈' : '👁️'}
              </button>
            </div>
            <div className="password-rules" aria-live="polite">
              <small className={`password-rule ${hasValidLength ? 'met' : 'unmet'}`}>
                {hasValidLength ? '✅' : '❌'} Entre 6 e 64 caracteres
              </small>
              <small className={`password-rule ${hasLetter ? 'met' : 'unmet'}`}>
                {hasLetter ? '✅' : '❌'} Pelo menos 1 letra
              </small>
              <small className={`password-rule ${hasNumber ? 'met' : 'unmet'}`}>
                {hasNumber ? '✅' : '❌'} Pelo menos 1 número
              </small>
            </div>
          </label>
          {feedback ? <div className="alert success">{feedback}</div> : null}
          {error ? <div className="alert error">{error}</div> : null}
          <button className="primary-button" type="submit" disabled={isSubmitting || code.length !== 6}>
            {isSubmitting ? 'Redefinindo...' : 'Redefinir senha'}
          </button>
          <button className="secondary-button" type="button" onClick={() => void handleResendCode()} disabled={isSubmitting}>
            Reenviar código
          </button>
        </form>
      )}
    </AuthShell>
  );
}
