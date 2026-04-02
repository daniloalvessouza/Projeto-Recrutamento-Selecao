import { Link } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const HOME_SECTIONS = [
  {
    title: 'Vagas',
    description: 'Busque oportunidades abertas e se candidate sem misturar com o resto do painel.',
    to: '/vacancies',
    action: 'Ver vagas',
    badge: 'Busca',
  },
  {
    title: 'Minhas Vagas',
    description: 'Cadastre vagas, acompanhe candidatos e organize o processo seletivo em uma area propria.',
    to: '/my-vacancies',
    action: 'Gerenciar vagas',
    badge: 'Recrutador',
  },
  {
    title: 'Candidaturas',
    description: 'Veja seu historico de inscricoes e acompanhe rapidamente em que etapa cada vaga esta.',
    to: '/my-applications',
    action: 'Ver candidaturas',
    badge: 'Candidato',
  },
];

export function HomePage() {
  const { user } = useAuth();
  const role = user?.role ?? 'candidate';
  const sections = HOME_SECTIONS.filter((section) => {
    if (section.to === '/vacancies') {
      return role === 'candidate';
    }

    if (section.to === '/my-vacancies') {
      return role === 'recruiter';
    }

    if (section.to === '/my-applications') {
      return role === 'candidate';
    }

    return true;
  });

  return (
    <div className="home-page">
      <section className="panel hero-panel">
        <div>
          <span className="badge">{role === 'recruiter' ? 'Area do recrutador' : 'Area do candidato'}</span>
          <h2>Escolha uma area para continuar</h2>
          <p>
            Deixei a pagina inicial mais limpa para nao concentrar tudo em um lugar so.
            Use o menu lateral ou os atalhos abaixo para abrir apenas a parte que voce quer usar.
          </p>
        </div>
        <span className="chip hero-badge">Menu lateral modal</span>
      </section>

      <section className="home-grid">
        {sections.map((section) => (
          <article key={section.to} className="panel home-card">
            <span className="badge">{section.badge}</span>
            <h3>{section.title}</h3>
            <p className="muted">{section.description}</p>
            <div className="home-card-footer">
              <Link className="home-link" to={section.to}>
                {section.action} →
              </Link>
            </div>
          </article>
        ))}
      </section>
    </div>
  );
}