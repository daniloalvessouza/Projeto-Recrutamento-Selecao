import { AxiosError } from 'axios';
import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';

import { useAuth } from '../contexts/AuthContext';
import { api } from '../lib/api';
import type { Application, Vacancy } from '../types';

export function VacancyDetailsPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();

  const [vacancy, setVacancy] = useState<Vacancy | null>(null);
  const [applications, setApplications] = useState<Application[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isApplying, setIsApplying] = useState(false);
  const [feedback, setFeedback] = useState('');
  const [error, setError] = useState('');

  const isCandidate = user?.role === 'candidate';
  const isRecruiter = user?.role === 'recruiter';

  const appliedVacancyIds = useMemo(() => applications.map((a) => a.vacancy.id), [applications]);
  const alreadyApplied = vacancy ? appliedVacancyIds.includes(vacancy.id) : false;
  const isMine = vacancy ? vacancy.createdBy.id === user?.id : false;

  const sections = useMemo(() => {
    if (!vacancy) {
      return [] as string[];
    }

    return vacancy.description.split('\n\n').filter((part) => part.trim());
  }, [vacancy]);

  const techs = useMemo(() => {
    const techSection = sections.find((part) => part.toLowerCase().includes('tecnologias:'));
    if (!techSection) {
      return [] as string[];
    }

    return techSection
      .split(':')[1]
      ?.split(',')
      .map((item) => item.trim())
      .filter(Boolean) ?? [];
  }, [sections]);

  const hashtags = useMemo(() => {
    return techs.map((tech) => {
      const normalized = tech
        .toLowerCase()
        .replace(/\s+/g, '')
        .replace(/\+/g, 'plus')
        .replace(/#/g, '')
        .replace(/\./g, '');

      return normalized === 'go' ? 'golang' : normalized;
    });
  }, [techs]);

  useEffect(() => {
    const load = async () => {
      setError('');
      setIsLoading(true);

      try {
        const vacancyResponse = await api.get<{ vacancy: Vacancy }>(`/vacancies/${id}`);
        setVacancy(vacancyResponse.data.vacancy);

        if (isCandidate) {
          const appsResponse = await api.get<{ applications: Application[] }>('/users/me/applications', { params: { page: 1, pageSize: 100 } });
          setApplications(appsResponse.data.applications);
        }
      } catch (err) {
        setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao carregar vaga.') : 'Erro ao carregar vaga.');
      } finally {
        setIsLoading(false);
      }
    };

    if (id) {
      void load();
    }
  }, [id, isCandidate]);

  const handleApply = async () => {
    if (!vacancy || !isCandidate) {
      return;
    }

    setError('');
    setFeedback('');
    setIsApplying(true);
    try {
      await api.post(`/vacancies/${vacancy.id}/apply`);
      setFeedback('Candidatura enviada com sucesso.');
      setApplications((current) => [
        ...current,
        {
          id: Date.now(),
          status: 'aplicado',
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString(),
          candidate: { id: user?.id ?? 0, email: user?.email ?? '' },
          vacancy,
        },
      ]);
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao se candidatar.') : 'Erro ao se candidatar.');
    } finally {
      setIsApplying(false);
    }
  };

  if (isLoading) {
    return <div className="panel"><p className="muted">Carregando detalhes da vaga...</p></div>;
  }

  if (!vacancy) {
    return <div className="panel"><p className="muted">Vaga nao encontrada.</p></div>;
  }

  return (
    <div className="vacancy-details-page">
      {feedback ? <div className="alert success">{feedback}</div> : null}
      {error ? <div className="alert error">{error}</div> : null}

      <article className="panel vacancy-details-panel">
        <div className="vacancy-details-header">
          <div>
            <h2>{vacancy.title}</h2>
            <p className="muted">📍 {vacancy.location} &middot; {vacancy.workModel}</p>
            <p className="muted">Publicado por {vacancy.createdBy.email}</p>
          </div>
          <span className="chip">ID #{vacancy.id}</span>
        </div>

        {techs.length > 0 ? (
          <>
            <div className="vacancy-techs">
              {techs.map((tech) => (
                <span key={tech} className="tech-badge">⚙️ {tech}</span>
              ))}
            </div>
            <div className="vacancy-hashtags">
              {hashtags.map((tag) => (
                <span key={tag} className="hashtag-badge">#{tag}</span>
              ))}
            </div>
          </>
        ) : null}

        <div className="vacancy-description-blocks">
          {sections.map((section, index) => (
            <section key={`${index}-${section.slice(0, 20)}`} className="vacancy-description-section">
              <p>{section}</p>
            </section>
          ))}
        </div>

        <div className="vacancy-details-actions">
          <Link className="secondary-button" to="/vacancies">&larr; Voltar para vagas</Link>

          {isCandidate ? (
            <button
              className="primary-button"
              type="button"
              onClick={() => void handleApply()}
              disabled={alreadyApplied || isMine || isApplying}
            >
              {isMine ? 'Sua vaga' : alreadyApplied ? 'Ja candidatado' : isApplying ? 'Enviando...' : 'Candidatar-se'}
            </button>
          ) : null}

          {isRecruiter ? (
            <button className="primary-button" type="button" onClick={() => void navigate('/my-vacancies')}>
              Ir para Minhas Vagas
            </button>
          ) : null}
        </div>
      </article>
    </div>
  );
}