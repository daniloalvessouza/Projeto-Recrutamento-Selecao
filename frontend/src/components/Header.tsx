import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const PAGE_TITLES: Record<string, { title: string; subtitle: string }> = {
  '/': { title: 'Painel', subtitle: 'Gerencie vagas, candidaturas e etapas em um so lugar.' },
  '/vacancies': { title: 'Vagas', subtitle: 'Explore e candidate-se as oportunidades disponiveis.' },
  '/my-vacancies': { title: 'Minhas Vagas', subtitle: 'Vagas publicadas por voce.' },
  '/my-applications': { title: 'Candidaturas', subtitle: 'Historico das vagas em que voce se inscreveu.' },
  '/my-profile': { title: 'Meus Dados', subtitle: 'Gerencie seu curriculo e dados profissionais.' },
};

export function Header({
  onMenuToggle,
  showMenuButton,
}: {
  onMenuToggle: () => void;
  showMenuButton: boolean;
}) {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const { pathname } = useLocation();
  const page = pathname.startsWith('/vacancies/')
    ? { title: 'Detalhes da Vaga', subtitle: 'Veja requisitos, stack e informacoes completas da oportunidade.' }
    : pathname.startsWith('/my-vacancies/')
      ? { title: 'Detalhes da Vaga', subtitle: 'Acompanhe os inscritos e avance as etapas do processo seletivo.' }
    : (PAGE_TITLES[pathname] ?? PAGE_TITLES['/']);

  useEffect(() => {
    const handleOutsideClick = (event: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false);
      }
    };

    document.addEventListener('mousedown', handleOutsideClick);
    return () => document.removeEventListener('mousedown', handleOutsideClick);
  }, []);

  const handleGoProfile = () => {
    setMenuOpen(false);
    void navigate('/my-profile');
  };

  const handleLogout = async () => {
    setMenuOpen(false);
    await logout();
    void navigate('/login');
  };

  return (
    <header className="app-header">
      {showMenuButton ? (
        <button
          className="menu-toggle"
          type="button"
          aria-label="Abrir ou fechar menu"
          onClick={onMenuToggle}
        >
          ☰
        </button>
      ) : null}

      <div className="header-title">
        <h1>{page.title}</h1>
        <p>{page.subtitle}</p>
      </div>

      <div className="header-user" ref={menuRef}>
        <button
          className="header-user-trigger"
          type="button"
          onClick={() => setMenuOpen((value) => !value)}
          aria-expanded={menuOpen}
          aria-haspopup="menu"
        >
          <div className="user-avatar">{(user?.fullName?.[0] ?? user?.email?.[0])?.toUpperCase()}</div>
          <span className="user-email">{user?.fullName || user?.email}</span>
        </button>

        {menuOpen ? (
          <div className="header-user-menu" role="menu">
            <button className="header-user-menu-item" type="button" onClick={handleGoProfile}>
              Gerenciar meus dados
            </button>
            <button className="header-user-menu-item danger" type="button" onClick={() => void handleLogout()}>
              Deslogar
            </button>
          </div>
        ) : null}
      </div>
    </header>
  );
}
