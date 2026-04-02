import { Link } from 'react-router-dom';
import type { Vacancy } from '../types';

const TECH_ICONS: Record<string, string> = {
  'go': '🐹',
  'python': '🐍',
  'typescript': '📘',
  'react': '⚛️',
  'node': '🟢',
  'docker': '🐳',
  'kubernetes': '☸️',
  'postgres': '🐘',
  'postgresql': '🐘',
  'redis': '🔴',
  'aws': '☁️',
  'gcp': '☁️',
  'github': '🐙',
  'terraform': '🏗️',
  'prometheus': '📊',
  'grafana': '📈',
  'jest': '🃏',
  'cypress': '🌳',
  'vite': '⚡',
  'tailwind': '🎨',
  'graphql': '◇',
};

export function VacancyCard({
  vacancy,
  isApplied,
  isMine,
  isApplying,
  viewerRole,
  onApply,
}: {
  vacancy: Vacancy;
  isApplied: boolean;
  isMine: boolean;
  isApplying: boolean;
  viewerRole?: 'recruiter' | 'candidate';
  onApply: (id: number) => void;
}) {
  const lines = vacancy.description.split('\n').filter((l) => l.trim());

  // Extrair tecnologias da descrição
  const techLine = lines.find((l) => l.toLowerCase().includes('tecnologia'));
  const techs = techLine
    ? techLine
        .split(':')[1]
        ?.split(',')
        .map((t) => t.trim().toLowerCase())
        .filter(Boolean) ?? []
    : [];

  const hashtags = techs.map((tech) => {
    const normalized = tech
      .replace(/\s+/g, '')
      .replace(/\+/g, 'plus')
      .replace(/#/g, '')
      .replace(/\./g, '')
      .toLowerCase();

    if (normalized === 'go') {
      return 'golang';
    }

    return normalized;
  });

  // Extrair outros dados estruturados
  const experienciaLine = lines.find((l) => l.toLowerCase().includes('experiencia'));
  const salarioLine = lines.find((l) => l.toLowerCase().includes('salario'));

  const experience = experienciaLine?.split(':')[1]?.trim() ?? '';
  const salary = salarioLine?.split(':')[1]?.trim() ?? '';

  // Descrição principal (primeiras 2-3 linhas antes de seções)
  const mainDescription = lines
    .slice(0, 1)
    .join('\n')
    .substring(0, 120);

  const canApply = viewerRole === 'candidate';
  const disabled = !canApply || isMine || isApplied || isApplying;

  const actionLabel = !canApply
    ? (isMine ? '👤 Sua vaga' : '📌 Apenas visualizacao')
    : isMine
      ? '👤 Sua vaga'
      : isApplied
        ? '✓ Ja candidatado'
        : isApplying
          ? '⏳ Enviando...'
          : '🚀 Candidatar-se';

  return (
    <div className="vacancy-card">
      <div className="vacancy-header">
        <div className="vacancy-title-section">
          <h3>{vacancy.title}</h3>
          <p className="vacancy-location">
            📍 {vacancy.location} &middot; {vacancy.workModel === 'hibrido' ? '🏢🏠' : vacancy.workModel === 'remoto' ? '🌐' : '🏢'}
          </p>
        </div>
        <span className="chip vacancy-recruiter">{vacancy.createdBy.email}</span>
      </div>

      <p className="vacancy-excerpt">{mainDescription}</p>

      {techs.length > 0 && (
        <>
          <div className="vacancy-techs">
            {techs.slice(0, 6).map((tech) => (
              <span key={tech} className="tech-badge" title={tech}>
                {TECH_ICONS[tech.toLowerCase()] ?? '⚙️'} {tech}
              </span>
            ))}
            {techs.length > 6 && <span className="tech-badge-more">+{techs.length - 6}</span>}
          </div>

          <div className="vacancy-hashtags">
            {hashtags.slice(0, 8).map((tag) => (
              <span key={tag} className="hashtag-badge">
                #{tag}
              </span>
            ))}
          </div>
        </>
      )}

      <div className="vacancy-meta">
        {experience && <span className="meta-item">📚 {experience}</span>}
        {salary && <span className="meta-item">💰 {salary}</span>}
        <span className="meta-item muted">📅 {new Date(vacancy.createdAt).toLocaleDateString('pt-BR')}</span>
      </div>

      <div className="vacancy-actions-row">
        <Link className="secondary-button vacancy-details-link" to={`/vacancies/${vacancy.id}`}>
          Ver detalhes
        </Link>

        <button
          className={`primary-button vacancy-button${isApplying ? ' is-loading' : ''}`}
          type="button"
          onClick={() => void onApply(vacancy.id)}
          disabled={disabled}
        >
          {actionLabel}
        </button>
      </div>
    </div>
  );
}
