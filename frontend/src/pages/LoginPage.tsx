import { AxiosError } from 'axios';
import { FormEvent, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';

import { AuthShell } from '../components/AuthShell';
import { useAuth } from '../contexts/AuthContext';

const EMAIL_REGEX_PATTERN = "^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}$";
const PASSWORD_REGEX_PATTERN = "^(?=.*[A-Za-z])(?=.*\\d).{6,64}$";

export function LoginPage() {
  const navigate = useNavigate();
  const { login } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const hasValidLength = password.length >= 6 && password.length <= 64;
  const hasLetter = /[A-Za-z]/.test(password);
  const hasNumber = /\d/.test(password);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    setIsSubmitting(true);

    try {
      await login({ email, password });
      navigate('/', { replace: true });
    } catch (err) {
      const message =
        err instanceof AxiosError ? err.response?.data?.error ?? 'Não foi possível entrar.' : 'Não foi possível entrar.';
      setError(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <AuthShell
      title="Entrar"
      subtitle="Use seu e-mail e senha para acessar suas vagas e candidaturas."
      alternateLabel="Ainda não tem conta?"
      alternateHref="/register"
      alternateText="Criar conta"
    >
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
        {error ? <div className="alert error">{error}</div> : null}
        <Link className="auth-inline-link" to="/forgot-password">
          Esqueci minha senha
        </Link>
        <button className="primary-button" type="submit" disabled={isSubmitting}>
          {isSubmitting ? 'Entrando...' : 'Entrar'}
        </button>
      </form>
    </AuthShell>
  );
}