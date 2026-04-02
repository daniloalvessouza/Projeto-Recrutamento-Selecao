import { NavLink } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const RECRUITER_ITEMS = [
  { to: '/', label: 'Painel', icon: '🏠' },
  { to: '/analytics', label: 'Analytics', icon: '📊' },
  { to: '/my-vacancies', label: 'Minhas Vagas', icon: '👥' },
];

const CANDIDATE_ITEMS = [
  { to: '/', label: 'Painel', icon: '🏠' },
  { to: '/vacancies', label: 'Vagas', icon: '💼' },
  { to: '/my-applications', label: 'Candidaturas', icon: '📄' },
];

export function Sidebar({
  onClose,
  showCloseButton = false,
}: {
  onClose?: () => void;
  showCloseButton?: boolean;
}) {
  const { logout, user } = useAuth();
  const navItems = user?.role === 'recruiter' ? RECRUITER_ITEMS : CANDIDATE_ITEMS;

  return (
    <aside className="sidebar">
      <div className="sidebar-topbar">
        <div className="sidebar-logo">
          <span className="sidebar-logo-icon">🎯</span>
          <span className="sidebar-logo-text">R&amp;S</span>
        </div>

        {showCloseButton ? (
          <button
            className="sidebar-close"
            type="button"
            aria-label="Fechar menu"
            onClick={onClose}
          >
            ✕
          </button>
        ) : null}
      </div>

      <nav className="sidebar-nav">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.to === '/'}
            className={({ isActive }) => `sidebar-nav-item${isActive ? ' active' : ''}`}
            onClick={onClose}
          >
            <span className="sidebar-nav-icon">{item.icon}</span>
            <span className="sidebar-nav-label">{item.label}</span>
          </NavLink>
        ))}
      </nav>

      <div className="sidebar-footer">
        <button
          className="sidebar-logout"
          type="button"
          onClick={() => void logout()}
        >
          <span>🚪</span>
          <span>Sair</span>
        </button>
      </div>
    </aside>
  );
}
