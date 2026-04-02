import { AxiosError } from 'axios';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';

import { api } from '../lib/api';
import type { Application, Vacancy } from '../types';

const applicationStages = ['aplicado', 'triagem', 'entrevista', 'teste', 'oferta', 'aprovado', 'reprovado'] as const;

const stageLabels: Record<(typeof applicationStages)[number], string> = {
  aplicado: 'Aplicado',
  triagem: 'Triagem',
  entrevista: 'Entrevista',
  teste: 'Teste',
  oferta: 'Oferta',
  aprovado: 'Aprovado',
  reprovado: 'Reprovado',
};

const TECH_ICONS: Record<string, string> = {
  go: '🐹',
  python: '🐍',
  typescript: '📘',
  react: '⚛️',
  node: '🟢',
  docker: '🐳',
  kubernetes: '☸️',
  postgres: '🐘',
  postgresql: '🐘',
  redis: '🔴',
  aws: '☁️',
  gcp: '☁️',
  github: '🐙',
  terraform: '🏗️',
  prometheus: '📊',
  grafana: '📈',
  jest: '🃏',
  cypress: '🌳',
  vite: '⚡',
  tailwind: '🎨',
  graphql: '◇',
};

const SENIORITY_MIN_YEARS: Record<string, number> = {
  junior: 1,
  pleno: 3,
  senior: 5,
  especialista: 6,
  lead: 7,
};

const TECH_ALIASES: Record<string, string[]> = {
  go: ['golang'],
  golang: ['go'],
  js: ['javascript', 'node', 'nodejs'],
  node: ['nodejs', 'javascript', 'js'],
  nodejs: ['node', 'javascript', 'js'],
  postgres: ['postgresql'],
  postgresql: ['postgres'],
};

const normalizeSkill = (value: string) => value.toLowerCase().replace(/\s+/g, '').replace(/\./g, '');

const extractRequiredExperienceYears = (description: string): number | null => {
  const experienceLine = description
    .split('\n')
    .find((line) => line.toLowerCase().includes('experiencia minima'));

  if (!experienceLine) {
    return null;
  }

  const details = experienceLine.split(':')[1]?.trim().toLowerCase() ?? '';
  const numberMatch = details.match(/(\d+)/);
  if (numberMatch?.[1]) {
    return Number(numberMatch[1]);
  }

  const seniorityMatch = Object.keys(SENIORITY_MIN_YEARS).find((level) => details.includes(level));
  return seniorityMatch ? SENIORITY_MIN_YEARS[seniorityMatch] : null;
};

const calculateFitPercentage = (
  candidateSkills: string[],
  candidateExperienceYears: number | undefined,
  requiredTechs: string[],
  requiredExperienceYears: number | null,
) => {
  const normalizedCandidateSkills = candidateSkills.map(normalizeSkill);
  const normalizedRequiredTechs = requiredTechs.map(normalizeSkill);

  const matchedTechCount = normalizedRequiredTechs.filter((requiredTech) => {
    const aliases = TECH_ALIASES[requiredTech] ?? [];
    const candidates = [requiredTech, ...aliases];

    return normalizedCandidateSkills.some((candidateSkill) =>
      candidates.some((item) => candidateSkill.includes(item) || item.includes(candidateSkill)),
    );
  }).length;

  const techScore = normalizedRequiredTechs.length > 0
    ? matchedTechCount / normalizedRequiredTechs.length
    : (normalizedCandidateSkills.length > 0 ? 0.75 : 0.5);

  let experienceScore = 0.65;
  if (requiredExperienceYears && requiredExperienceYears > 0) {
    if (candidateExperienceYears && candidateExperienceYears > 0) {
      experienceScore = Math.min(candidateExperienceYears / requiredExperienceYears, 1);
    } else {
      experienceScore = 0.35;
    }
  } else if (candidateExperienceYears && candidateExperienceYears > 0) {
    experienceScore = 0.85;
  }

  return Math.round((techScore * 0.7 + experienceScore * 0.3) * 100);
};

const getCandidateDisplayName = (application: Application) => application.candidate.fullName || application.candidate.email;
const getCandidateInitial = (application: Application) => getCandidateDisplayName(application).trim().charAt(0).toUpperCase();

export function RecruiterVacancyDetailsPage() {
  const { id } = useParams();

  const [vacancy, setVacancy] = useState<Vacancy | null>(null);
  const [applications, setApplications] = useState<Application[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [updatingApplicationIds, setUpdatingApplicationIds] = useState<number[]>([]);
  const [selectedApplication, setSelectedApplication] = useState<Application | null>(null);
  const [lastUpdatedApplicationId, setLastUpdatedApplicationId] = useState<number | null>(null);
  const [toastMessage, setToastMessage] = useState('');
  const [feedback, setFeedback] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    if (!toastMessage) {
      return;
    }

    const timeoutId = window.setTimeout(() => setToastMessage(''), 3000);
    return () => window.clearTimeout(timeoutId);
  }, [toastMessage]);

  const loadDetails = useCallback(async () => {
    if (!id) {
      return;
    }

    setError('');
    setIsLoading(true);
    try {
      const [vacancyRes, applicationsRes] = await Promise.all([
        api.get<{ vacancy: Vacancy }>(`/vacancies/${id}`),
        api.get<{ applications: Application[] }>(`/users/me/vacancies/${id}/applications`, { params: { page: 1, pageSize: 100 } }),
      ]);
      setVacancy(vacancyRes.data.vacancy);
      setApplications(applicationsRes.data.applications);
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao carregar os detalhes da vaga.') : 'Erro ao carregar os detalhes da vaga.');
    } finally {
      setIsLoading(false);
    }
  }, [id]);

  useEffect(() => {
    void loadDetails();
  }, [loadDetails]);

  useEffect(() => {
    if (!selectedApplication) {
      return;
    }

    const refreshedSelected = applications.find((application) => application.id === selectedApplication.id) ?? null;
    if (!refreshedSelected) {
      setSelectedApplication(null);
      return;
    }

    if (refreshedSelected !== selectedApplication) {
      setSelectedApplication(refreshedSelected);
    }
  }, [applications, selectedApplication]);

  const handleUpdateApplicationStatus = async (applicationId: number, status: string) => {
    setFeedback('');
    setError('');
    setUpdatingApplicationIds((current) => [...current, applicationId]);
    try {
      await api.patch(`/applications/${applicationId}/status`, { status });
      setFeedback('Etapa atualizada com sucesso.');
      setToastMessage(`Etapa alterada para ${stageLabels[status as keyof typeof stageLabels] ?? status}.`);
      setLastUpdatedApplicationId(applicationId);

      const updatedAt = new Date().toISOString();
      setApplications((current) => current.map((application) => (
        application.id === applicationId
          ? { ...application, status, updatedAt }
          : application
      )));
      setSelectedApplication((current) => (
        current && current.id === applicationId
          ? { ...current, status, updatedAt }
          : current
      ));

      window.setTimeout(() => {
        setLastUpdatedApplicationId((current) => (current === applicationId ? null : current));
      }, 4500);

      await loadDetails();
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao atualizar etapa.') : 'Erro ao atualizar etapa.');
    } finally {
      setUpdatingApplicationIds((current) => current.filter((item) => item !== applicationId));
    }
  };

  const descriptionSections = useMemo(() => {
    if (!vacancy) {
      return [] as string[];
    }

    return vacancy.description.split('\n\n').filter((part) => part.trim());
  }, [vacancy]);

  const technologies = useMemo(() => {
    if (!vacancy) {
      return [] as string[];
    }

    const line = vacancy.description.split('\n').find((part) => part.toLowerCase().includes('tecnologia'));
    if (!line) {
      return [] as string[];
    }

    return line
      .split(':')[1]
      ?.split(',')
      .map((item) => item.trim().toLowerCase())
      .filter(Boolean) ?? [];
  }, [vacancy]);

  const requiredExperienceYears = useMemo(() => {
    if (!vacancy) {
      return null;
    }

    return extractRequiredExperienceYears(vacancy.description);
  }, [vacancy]);

  const getFitData = useCallback((application: Application) => {
    const candidateSkills = application.candidate.skills
      ?.split(',')
      .map((skill) => skill.trim())
      .filter(Boolean) ?? [];
    const fitPercentage = calculateFitPercentage(
      candidateSkills,
      application.candidate.experienceYears,
      technologies,
      requiredExperienceYears,
    );
    const fitClass = fitPercentage >= 80 ? 'fit-high' : fitPercentage >= 60 ? 'fit-medium' : 'fit-low';

    return { candidateSkills, fitPercentage, fitClass };
  }, [requiredExperienceYears, technologies]);

  const selectedFitData = useMemo(
    () => (selectedApplication ? getFitData(selectedApplication) : null),
    [getFitData, selectedApplication],
  );

  const selectedApplicationIndex = useMemo(
    () => (selectedApplication ? applications.findIndex((item) => item.id === selectedApplication.id) : -1),
    [applications, selectedApplication],
  );

  const canGoPreviousCandidate = selectedApplicationIndex > 0;
  const canGoNextCandidate = selectedApplicationIndex >= 0 && selectedApplicationIndex < applications.length - 1;

  const handleGoPreviousCandidate = () => {
    if (!canGoPreviousCandidate) {
      return;
    }

    setSelectedApplication(applications[selectedApplicationIndex - 1]);
  };

  const handleGoNextCandidate = () => {
    if (!canGoNextCandidate) {
      return;
    }

    setSelectedApplication(applications[selectedApplicationIndex + 1]);
  };

  if (isLoading) {
    return <article className="panel"><p className="muted">Carregando vaga e candidatos...</p></article>;
  }

  if (!vacancy) {
    return <article className="panel"><p className="muted">Vaga nao encontrada.</p></article>;
  }

  return (
    <div className="vacancy-details-page recruiter-vacancy-details-page">
      {toastMessage ? <div className="floating-toast success">{toastMessage}</div> : null}
      {feedback ? <div className="alert success">{feedback}</div> : null}
      {error ? <div className="alert error">{error}</div> : null}

      <article className="panel vacancy-details-panel">
        <div className="vacancy-details-header">
          <div>
            <h2>{vacancy.title}</h2>
            <p className="muted">📍 {vacancy.location} &middot; {vacancy.workModel}</p>
            <p className="muted">Publicada em {new Date(vacancy.createdAt).toLocaleDateString('pt-BR')}</p>
          </div>
          <span className="chip">{applications.length} inscrito(s)</span>
        </div>

        {technologies.length > 0 ? (
          <div className="vacancy-techs">
            {technologies.map((technology) => (
              <span key={technology} className="tech-badge" title={technology}>
                {TECH_ICONS[technology] ?? '⚙️'} {technology}
              </span>
            ))}
          </div>
        ) : null}

        <div className="vacancy-description-blocks">
          {descriptionSections.map((section, index) => (
            <section key={`${index}-${section.slice(0, 20)}`} className="vacancy-description-section">
              <p>{section}</p>
            </section>
          ))}
        </div>

        <div className="vacancy-details-actions recruiter-vacancy-actions">
          <Link className="secondary-button" to="/my-vacancies">&larr; Voltar para Minhas Vagas</Link>
        </div>
      </article>

      <article className="panel panel-wide">
        <div className="panel-heading">
          <div>
            <h2>Candidatos inscritos</h2>
            <p>Lista de pessoas que se candidataram nesta vaga.</p>
          </div>
        </div>

        <div className="list compact-list">
          {applications.length === 0 ? <p className="muted">Nenhum candidato inscrito nesta vaga ainda.</p> : null}

          {applications.map((application) => {
            const isUpdating = updatingApplicationIds.includes(application.id);
            const { candidateSkills, fitPercentage, fitClass } = getFitData(application);

            return (
              <div
                className="card recruiter-candidate-card selectable-card"
                key={application.id}
                role="button"
                tabIndex={0}
                onClick={() => setSelectedApplication(application)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault();
                    setSelectedApplication(application);
                  }
                }}
                aria-label={`Abrir detalhes de ${getCandidateDisplayName(application)}`}
              >
                <div className="recruiter-candidate-head">
                  <div className="recruiter-candidate-main">
                    <div className="candidate-avatar candidate-avatar-sm" aria-hidden="true">
                      {application.candidate.avatarUrl ? (
                        <img src={application.candidate.avatarUrl} alt={getCandidateDisplayName(application)} />
                      ) : (
                        <span>{getCandidateInitial(application)}</span>
                      )}
                    </div>
                    <div>
                      <strong>{getCandidateDisplayName(application)}</strong>
                      <span className="muted recruiter-candidate-subtitle">
                        {application.candidate.headline || application.candidate.email}
                      </span>
                    </div>
                  </div>

                  <div className="recruiter-candidate-chips">
                    <span className={`chip candidate-fit-chip ${fitClass}`}>
                      {fitPercentage}% apto
                    </span>
                    <span className={`chip application-status-chip status-${application.status}`}>
                      {stageLabels[application.status as keyof typeof stageLabels] ?? application.status}
                    </span>
                  </div>
                </div>

                <div className="recruiter-candidate-meta">
                  {application.candidate.location ? <span className="meta-item">📍 {application.candidate.location}</span> : null}
                  {application.candidate.experienceYears ? <span className="meta-item">📚 {application.candidate.experienceYears} ano(s)</span> : null}
                  {application.candidate.phone ? <span className="meta-item">📞 {application.candidate.phone}</span> : null}
                </div>

                {application.candidate.summary ? <p className="application-summary">{application.candidate.summary}</p> : null}

                {candidateSkills.length > 0 ? (
                  <div className="vacancy-hashtags recruiter-skill-tags">
                    {candidateSkills.slice(0, 8).map((skill) => (
                      <span className="hashtag-badge" key={`${application.id}-${skill}`}>#{skill.toLowerCase().replace(/\s+/g, '')}</span>
                    ))}
                  </div>
                ) : null}

                {application.candidate.education ? (
                  <div className="candidate-education-block">
                    <strong>Formacao</strong>
                    <p>{application.candidate.education}</p>
                  </div>
                ) : null}

                <div className="recruiter-candidate-links">
                  {application.candidate.portfolioUrl ? (
                    <a className="secondary-button vacancy-details-link" href={application.candidate.portfolioUrl} target="_blank" rel="noreferrer" onClick={(event) => event.stopPropagation()}>
                      Portfolio
                    </a>
                  ) : null}
                  {application.candidate.linkedinUrl ? (
                    <a className="secondary-button vacancy-details-link" href={application.candidate.linkedinUrl} target="_blank" rel="noreferrer" onClick={(event) => event.stopPropagation()}>
                      LinkedIn
                    </a>
                  ) : null}
                </div>

                <select
                  value={application.status}
                  disabled={isUpdating}
                  onClick={(event) => event.stopPropagation()}
                  onChange={(event) => void handleUpdateApplicationStatus(application.id, event.target.value)}
                >
                  {applicationStages.map((stage) => <option key={stage} value={stage}>{stageLabels[stage]}</option>)}
                </select>

                {lastUpdatedApplicationId === application.id ? (
                  <span className="status-update-note">✅ Etapa atualizada agora</span>
                ) : null}
              </div>
            );
          })}
        </div>
      </article>

      {selectedApplication ? (
        <div className="modal-backdrop" role="presentation" onClick={() => setSelectedApplication(null)}>
          <div className="modal-card candidate-details-modal" role="dialog" aria-modal="true" aria-label="Detalhes do candidato" onClick={(event) => event.stopPropagation()}>
            <div className="panel-heading">
              <div className="candidate-modal-header-main">
                <div className="candidate-avatar candidate-avatar-lg" aria-hidden="true">
                  {selectedApplication.candidate.avatarUrl ? (
                    <img src={selectedApplication.candidate.avatarUrl} alt={getCandidateDisplayName(selectedApplication)} />
                  ) : (
                    <span>{getCandidateInitial(selectedApplication)}</span>
                  )}
                </div>
                <div>
                  <h3>{getCandidateDisplayName(selectedApplication)}</h3>
                  <p>{selectedApplication.candidate.headline || selectedApplication.candidate.email}</p>
                </div>
              </div>
              <button className="secondary-button" type="button" onClick={() => setSelectedApplication(null)}>
                Fechar
              </button>
            </div>

            <div className="recruiter-candidate-meta candidate-modal-meta">
              {selectedApplication.candidate.location ? <span className="meta-item">📍 {selectedApplication.candidate.location}</span> : null}
              {selectedApplication.candidate.experienceYears ? <span className="meta-item">📚 {selectedApplication.candidate.experienceYears} ano(s)</span> : null}
              {selectedApplication.candidate.phone ? <span className="meta-item">📞 {selectedApplication.candidate.phone}</span> : null}
              <span className="meta-item">🗓️ Candidatura em {new Date(selectedApplication.createdAt).toLocaleDateString('pt-BR')}</span>
            </div>

            <div className="recruiter-candidate-chips candidate-modal-chips">
              <span className={`chip candidate-fit-chip ${selectedFitData?.fitClass ?? 'fit-medium'}`}>
                {selectedFitData?.fitPercentage ?? 0}% apto para a vaga
              </span>
              <span className={`chip application-status-chip status-${selectedApplication.status}`}>
                {stageLabels[selectedApplication.status as keyof typeof stageLabels] ?? selectedApplication.status}
              </span>
            </div>

            {selectedApplication.candidate.summary ? (
              <div className="candidate-education-block">
                <strong>Resumo profissional</strong>
                <p>{selectedApplication.candidate.summary}</p>
              </div>
            ) : null}

            {selectedFitData && selectedFitData.candidateSkills.length > 0 ? (
              <div className="vacancy-hashtags recruiter-skill-tags">
                {selectedFitData.candidateSkills.map((skill) => (
                  <span className="hashtag-badge" key={`modal-${selectedApplication.id}-${skill}`}>
                    #{skill.toLowerCase().replace(/\s+/g, '')}
                  </span>
                ))}
              </div>
            ) : null}

            {selectedApplication.candidate.education ? (
              <div className="candidate-education-block">
                <strong>Formacao</strong>
                <p>{selectedApplication.candidate.education}</p>
              </div>
            ) : null}

            <div className="candidate-modal-links">
              {selectedApplication.candidate.portfolioUrl ? (
                <a className="secondary-button vacancy-details-link" href={selectedApplication.candidate.portfolioUrl} target="_blank" rel="noreferrer">
                  Portfolio
                </a>
              ) : null}
              {selectedApplication.candidate.linkedinUrl ? (
                <a className="secondary-button vacancy-details-link" href={selectedApplication.candidate.linkedinUrl} target="_blank" rel="noreferrer">
                  LinkedIn
                </a>
              ) : null}
            </div>

            <div className="candidate-modal-navigation">
              <button className="secondary-button" type="button" onClick={handleGoPreviousCandidate} disabled={!canGoPreviousCandidate}>
                &larr; Anterior candidato
              </button>
              <span className="muted">{selectedApplicationIndex + 1} de {applications.length}</span>
              <button className="secondary-button" type="button" onClick={handleGoNextCandidate} disabled={!canGoNextCandidate}>
                Proximo candidato &rarr;
              </button>
            </div>

            {selectedApplication.updatedAt ? (
              <span className="muted modal-updated-at">
                Última atualização: {new Date(selectedApplication.updatedAt).toLocaleString('pt-BR')}
              </span>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}
