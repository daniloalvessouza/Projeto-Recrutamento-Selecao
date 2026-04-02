import { Link } from 'react-router-dom';

export function AuthShell({
  title,
  subtitle,
  alternateLabel,
  alternateHref,
  alternateText,
  children,
}: {
  title: string;
  subtitle: string;
  alternateLabel: string;
  alternateHref: string;
  alternateText: string;
  children: React.ReactNode;
}) {
  return (
    <div className="auth-page">
      <div className="auth-card">
        <span className="badge">Recrutamento & Seleção</span>
        <h1>{title}</h1>
        <p>{subtitle}</p>
        {children}
        <div className="auth-footer">
          <span>{alternateLabel}</span>
          <Link to={alternateHref}>{alternateText}</Link>
        </div>
      </div>
    </div>
  );
}