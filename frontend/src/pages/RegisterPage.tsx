import { AxiosError } from 'axios';
import { FormEvent, useState } from 'react';
import { useNavigate } from 'react-router-dom';

import { AuthShell } from '../components/AuthShell';
import { useAuth } from '../contexts/AuthContext';

const EMAIL_REGEX_PATTERN = "^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}$";
const PASSWORD_REGEX_PATTERN = "^(?=.*[A-Za-z])(?=.*\\d).{6,64}$";

export function RegisterPage() {
  const navigate = useNavigate();
  const { register, verifyEmail, resendVerificationCode } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [role, setRole] = useState<'recruiter' | 'candidate'>('candidate');
  const [verificationCode, setVerificationCode] = useState('');
  const [registeredEmail, setRegisteredEmail] = useState('');
  const [debugCode, setDebugCode] = useState('');
  const [isAwaitingVerification, setIsAwaitingVerification] = useState(false);
  const [error, setError] = useState('');
  const [feedback, setFeedback] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const hasValidLength = password.length >= 6 && password.length <= 64;
  const hasLetter = /[A-Za-z]/.test(password);
  const hasNumber = /\d/.test(password);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    setFeedback('');
    setIsSubmitting(true);

    try {
      const response = await register({ email, password, role });
      setRegisteredEmail(response.email);
      setDebugCode(response.debugCode ?? '');
      setIsAwaitingVerification(true);
      setFeedback(response.message);
    } catch (err) {
      const message =
        err instanceof AxiosError
          ? err.response?.data?.error ?? 'Não foi possível criar sua conta.'
          : 'Não foi possível criar sua conta.';
      setError(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleVerifyCode = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    setFeedback('');
    setIsSubmitting(true);

    try {
      const response = await verifyEmail({ email: registeredEmail, code: verificationCode });
      setFeedback(response.message);
      setTimeout(() => {
        navigate('/login', { replace: true });
      }, 800);
    } catch (err) {
      const message =
        err instanceof AxiosError
          ? err.response?.data?.error ?? 'Não foi possível validar o código.'
          : 'Não foi possível validar o código.';
      setError(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleResendCode = async () => {
    setError('');
    setFeedback('');
    setIsSubmitting(true);

    try {
      const response = await resendVerificationCode({ email: registeredEmail });
      setFeedback(response.message);
      setDebugCode(response.debugCode ?? '');
    } catch (err) {
      const message =
        err instanceof AxiosError
          ? err.response?.data?.error ?? 'Não foi possível reenviar o código.'
          : 'Não foi possível reenviar o código.';
      setError(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <AuthShell
      title="Criar conta"
      subtitle="Cadastre-se para publicar vagas e acompanhar suas candidaturas."
      alternateLabel="Já possui conta?"
      alternateHref="/login"
      alternateText="Fazer login"
    >
      {!isAwaitingVerification ? (
        <form className="form" onSubmit={handleSubmit}>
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
          <label>
            <span>Tipo de conta</span>
            <select value={role} onChange={(event) => setRole(event.target.value as 'recruiter' | 'candidate')}>
              <option value="candidate">Candidato</option>
              <option value="recruiter">Recrutador</option>
            </select>
          </label>
          <label>
            <span>Senha</span>
            <div className="password-input-wrap">
              <input
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(event) => setPassword(event.target.value)}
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
          <button className="primary-button" type="submit" disabled={isSubmitting}>
            {isSubmitting ? 'Criando conta...' : 'Criar conta'}
          </button>
        </form>
      ) : (
        <form className="form" onSubmit={handleVerifyCode}>
          <div className="alert success">Conta criada para <strong>{registeredEmail}</strong>. Digite o código enviado ao e-mail.</div>
          {debugCode ? (
            <div className="alert success">
              Código (modo debug): <strong>{debugCode}</strong>
            </div>
          ) : null}
          <label>
            <span>Código de verificação</span>
            <input
              type="text"
              inputMode="numeric"
              autoComplete="one-time-code"
              value={verificationCode}
              onChange={(event) => setVerificationCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
              pattern="^\d{6}$"
              title="Digite o código de 6 dígitos"
              placeholder="000000"
              required
            />
          </label>
          {feedback ? <div className="alert success">{feedback}</div> : null}
          {error ? <div className="alert error">{error}</div> : null}
          <button className="primary-button" type="submit" disabled={isSubmitting || verificationCode.length !== 6}>
            {isSubmitting ? 'Validando...' : 'Validar código'}
          </button>
          <button className="secondary-button" type="button" onClick={() => void handleResendCode()} disabled={isSubmitting}>
            Reenviar código
          </button>
        </form>
      )}
    </AuthShell>
  );
}