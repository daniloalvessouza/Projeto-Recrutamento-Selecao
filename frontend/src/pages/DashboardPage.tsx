import { AxiosError } from 'axios';
import { FormEvent, useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';

import { useAuth } from '../contexts/AuthContext';
import { api } from '../lib/api';
import type { Application, PaginationMeta, Vacancy } from '../types';
import { VacancyCard } from '../components/VacancyCard';

type VacancyForm = {
  title: string;
  description: string;
  location: string;
  workModel: string;
  technologies: string[];
};

const initialVacancyForm: VacancyForm = {
  title: '',
  description: '',
  location: '',
  workModel: 'Remoto',
  technologies: [],
};

const LANGUAGE_OPTIONS = [
  'Go',
  'Python',
  'TypeScript',
  'JavaScript',
  'Java',
  'C#',
  'PHP',
  'Ruby',
  'Kotlin',
  'Swift',
  'Rust',
  'Dart',
  'SQL',
  'React',
  'Node.js',
  'Docker',
  'Kubernetes',
  'AWS',
];

const LOCATION_SUGGESTIONS = [
  'São Paulo, SP',
  'Rio de Janeiro, RJ',
  'Belo Horizonte, MG',
  'Curitiba, PR',
  'Porto Alegre, RS',
  'Campinas, SP',
  'Recife, PE',
  'Florianópolis, SC',
  'Salvador, BA',
  'Brasília, DF',
  'Fortaleza, CE',
  'Manaus, AM',
  'Goiânia, GO',
  'Remoto (Brasil)',
  'Híbrido - São Paulo, SP',
  'Híbrido - Rio de Janeiro, RJ',
];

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

const stageDescriptions: Record<(typeof applicationStages)[number], string> = {
  aplicado: 'Currículo enviado e aguardando triagem.',
  triagem: 'Perfil em análise inicial do recrutador.',
  entrevista: 'Etapa de entrevista em andamento.',
  teste: 'Desafio técnico sendo avaliado.',
  oferta: 'Oferta em preparação ou negociação.',
  aprovado: 'Você foi aprovado nesta vaga.',
  reprovado: 'Processo encerrado para esta candidatura.',
};

const TECH_ICONS: Record<string, string> = {
  go: '🐹',
  python: '🐍',
  typescript: '📘',
  react: '⚛️',
  node: '🟢',
  docker: '🐳',
  javascript: '🟨',
  java: '☕',
  'c#': '💠',
  php: '🐘',
  ruby: '💎',
  kotlin: '🅺',
  swift: '🕊️',
  rust: '🦀',
  dart: '🎯',
  sql: '🗄️',
  kubernetes: '☸️',
  postgres: '🐘',
  'node.js': '🟢',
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

const getTechnologyIcon = (technology: string) => TECH_ICONS[technology.toLowerCase()] ?? '⚙️';

type Section = 'vacancies' | 'my-vacancies' | 'my-applications' | undefined;

export function DashboardPage({ section }: { section?: Section }) {
  const { user } = useAuth();
  const navigate = useNavigate();

  const isRecruiter = user?.role === 'recruiter';

  const [vacancies, setVacancies] = useState<Vacancy[]>([]);
  const [myVacancies, setMyVacancies] = useState<Vacancy[]>([]);
  const [applications, setApplications] = useState<Application[]>([]);
  const [applicationSearch, setApplicationSearch] = useState('');
  const [applicationStatusFilter, setApplicationStatusFilter] = useState<'todos' | (typeof applicationStages)[number]>('todos');
  const [search, setSearch] = useState('');
  const [vacancyForm, setVacancyForm] = useState(initialVacancyForm);
  const [isCreateVacancyModalOpen, setIsCreateVacancyModalOpen] = useState(false);
  const [createVacancyError, setCreateVacancyError] = useState('');
  const [feedback, setFeedback] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(true);
  const [isCreating, setIsCreating] = useState(false);
  const [vacancyActionLoadingId, setVacancyActionLoadingId] = useState<number | null>(null);
  const [vacancyToDelete, setVacancyToDelete] = useState<{ id: number; title: string } | null>(null);
  const [applyingIds, setApplyingIds] = useState<number[]>([]);
  const [page, setPage] = useState(1);
  const [pagination, setPagination] = useState<PaginationMeta>({
    page: 1,
    pageSize: 10,
    total: 0,
    totalPages: 1,
  });

  const appliedVacancyIds = useMemo(
    () => applications.map((a) => a.vacancy.id),
    [applications],
  );

  const filteredApplications = useMemo(() => {
    const normalizedSearch = applicationSearch.trim().toLowerCase();

    return applications.filter((application) => {
      const normalizedStatus = application.status.toLowerCase();
      const statusMatch = applicationStatusFilter === 'todos' || normalizedStatus === applicationStatusFilter;

      const title = application.vacancy.title.toLowerCase();
      const location = application.vacancy.location.toLowerCase();
      const description = application.vacancy.description.toLowerCase();

      const searchMatch = !normalizedSearch
        || title.includes(normalizedSearch)
        || location.includes(normalizedSearch)
        || description.includes(normalizedSearch);

      return statusMatch && searchMatch;
    });
  }, [applicationSearch, applicationStatusFilter, applications]);

  const applicationStats = useMemo(() => {
    const approved = filteredApplications.filter((app) => app.status === 'aprovado').length;
    const rejected = filteredApplications.filter((app) => app.status === 'reprovado').length;
    const inProgress = filteredApplications.length - approved - rejected;

    return {
      total: filteredApplications.length,
      inProgress,
      approved,
      rejected,
    };
  }, [filteredApplications]);

  const loadVacancies = useCallback(async (query = '', nextPage = 1) => {
    const res = await api.get<{ vacancies: Vacancy[]; pagination: PaginationMeta }>('/vacancies', {
      params: { ...(query ? { q: query } : {}), page: nextPage, pageSize: 6 },
    });
    setVacancies(res.data.vacancies);
    setPagination(res.data.pagination);
  }, []);

  const loadPrivateData = useCallback(async () => {
    if (isRecruiter) {
      const myVacRes = await api.get<{ vacancies: Vacancy[] }>('/users/me/vacancies', { params: { page: 1, pageSize: 100 } });
      setMyVacancies(myVacRes.data.vacancies);
    } else {
      const appsRes = await api.get<{ applications: Application[] }>('/users/me/applications', { params: { page: 1, pageSize: 20 } });
      setApplications(appsRes.data.applications);
    }
  }, [isRecruiter]);

  const loadAllData = useCallback(async (query = '', nextPage = 1) => {
    setError('');
    setIsLoading(true);
    try {
      const requests: Array<Promise<unknown>> = [];

      if (!isRecruiter && (!section || section === 'vacancies')) {
        requests.push(loadVacancies(query, nextPage));
      }

      if (isRecruiter || (!isRecruiter && section === 'my-applications')) {
        requests.push(loadPrivateData());
      }

      if (requests.length === 0) {
        requests.push(loadPrivateData());
      }

      await Promise.all(requests);
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao carregar painel.') : 'Erro ao carregar painel.');
    } finally {
      setIsLoading(false);
    }
  }, [isRecruiter, loadPrivateData, loadVacancies, section]);

  useEffect(() => { void loadAllData('', 1); }, [loadAllData]);

  const handleSearch = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setPage(1);
    await loadAllData(search, 1);
  };

  const handleCreateVacancy = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setFeedback('');
    setError('');
    setCreateVacancyError('');
    setIsCreating(true);
    try {
      const cleanDescription = vacancyForm.description.trim();
      const technologiesLine = vacancyForm.technologies.length > 0
        ? `Tecnologias: ${vacancyForm.technologies.join(', ')}`
        : '';

      const descriptionWithTechnologies = technologiesLine
        ? `${technologiesLine}\n\n${cleanDescription}`
        : cleanDescription;

      await api.post('/vacancies', {
        title: vacancyForm.title,
        location: vacancyForm.location,
        description: descriptionWithTechnologies,
        workModel: vacancyForm.workModel.toLowerCase(),
      });
      setFeedback('Vaga criada com sucesso.');
      setVacancyForm(initialVacancyForm);
      setIsCreateVacancyModalOpen(false);
      await loadAllData(search, page);
    } catch (err) {
      const message = err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao cadastrar vaga.') : 'Erro ao cadastrar vaga.';
      setCreateVacancyError(message);
    } finally { setIsCreating(false); }
  };

  const handleApply = async (vacancyId: number) => {
    setFeedback(''); setError('');
    setApplyingIds((c) => [...c, vacancyId]);
    try {
      await api.post(`/vacancies/${vacancyId}/apply`);
      setFeedback('Candidatura enviada com sucesso.');
      await loadAllData(search, page);
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao se candidatar.') : 'Erro ao se candidatar.');
    } finally { setApplyingIds((c) => c.filter((id) => id !== vacancyId)); }
  };

  const handlePageChange = async (nextPage: number) => {
    setPage(nextPage);
    await loadAllData(search, nextPage);
  };

  const handleConcludeVacancy = async (vacancyId: number) => {
    setFeedback('');
    setError('');
    setVacancyActionLoadingId(vacancyId);

    try {
      await api.patch(`/vacancies/${vacancyId}/status`, { status: 'concluida' });
      setFeedback('Vaga marcada como concluída.');
      await loadAllData(search, page);
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao concluir vaga.') : 'Erro ao concluir vaga.');
    } finally {
      setVacancyActionLoadingId(null);
    }
  };

  const handleDeleteVacancy = async (vacancyId: number) => {
    setFeedback('');
    setError('');
    setVacancyActionLoadingId(vacancyId);

    try {
      await api.delete(`/vacancies/${vacancyId}`);
      setFeedback('Vaga excluída com sucesso.');
      setVacancyToDelete(null);
      await loadAllData(search, page);
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao excluir vaga.') : 'Erro ao excluir vaga.');
    } finally {
      setVacancyActionLoadingId(null);
    }
  };

  const handleOpenDeleteModal = (vacancyId: number, title: string) => {
    setVacancyToDelete({ id: vacancyId, title });
  };

  const showVacancies    = !isRecruiter && (!section || section === 'vacancies');
  const showMyVacancies  = isRecruiter && (!section || section === 'my-vacancies');
  const showApplications = !isRecruiter && (!section || section === 'my-applications');

  return (
    <div className="dashboard-content">
      {feedback ? <div className="alert success">{feedback}</div> : null}
      {error    ? <div className="alert error">{error}</div>    : null}

      <div className="section-grid">

        {showVacancies && (
          <article className="panel panel-wide">
            <div className="panel-heading">
              <div><h2>Busca de vagas</h2><p>Pesquise por título, descrição ou localidade.</p></div>
            </div>

            <div className={`role-highlight ${isRecruiter ? 'recruiter' : 'candidate'}`}>
              <div>
                <strong>
                  {isRecruiter ? 'Modo Recrutador ativo' : 'Modo Candidato ativo'}
                </strong>
                <p>
                  {isRecruiter
                    ? 'Aqui você acompanha o mercado. Para publicar e gerenciar candidaturas, use Minhas Vagas.'
                    : 'Aqui você encontra vagas e pode enviar candidaturas rapidamente.'}
                </p>
              </div>
              <button
                className="secondary-button"
                type="button"
                onClick={() => void navigate(isRecruiter ? '/my-vacancies' : '/my-applications')}
              >
                {isRecruiter ? 'Ir para Minhas Vagas' : 'Ir para Minhas Candidaturas'}
              </button>
            </div>

            <form className="inline-form" onSubmit={handleSearch}>
              <input type="text" placeholder="Ex.: frontend, remoto, golang" value={search}
                onChange={(e) => setSearch(e.target.value)} />
              <button className="primary-button" type="submit">Buscar</button>
            </form>
            <div className="list">
              {isLoading && <p className="muted">Carregando vagas...</p>}
              {!isLoading && vacancies.length === 0 && <p className="muted">Nenhuma vaga encontrada.</p>}
              {vacancies.map((v) => {
                const isMine = v.createdBy.id === user?.id;
                const alreadyApplied = appliedVacancyIds.includes(v.id);
                const isApplying = applyingIds.includes(v.id);
                return (
                  <VacancyCard
                    key={v.id}
                    vacancy={v}
                    isMine={isMine}
                    isApplied={alreadyApplied}
                    isApplying={isApplying}
                    viewerRole={user?.role}
                    onApply={handleApply}
                  />
                );
              })}
            </div>
            <div className="pagination-bar">
              <button className="secondary-button" type="button"
                disabled={pagination.page <= 1 || isLoading}
                onClick={() => void handlePageChange(pagination.page - 1)}>&larr; Anterior</button>
              <span className="muted">Página {pagination.page} de {pagination.totalPages} &middot; {pagination.total} vaga(s)</span>
              <button className="secondary-button" type="button"
                disabled={pagination.page >= pagination.totalPages || isLoading}
                onClick={() => void handlePageChange(pagination.page + 1)}>Proxima &rarr;</button>
            </div>
          </article>
        )}

        {showMyVacancies && (
          <article className="panel panel-wide">
            <div className="panel-heading">
              <div>
                <h2>Vagas cadastradas</h2>
                <p>Veja os detalhes da vaga e clique para abrir os inscritos.</p>
              </div>
              <button
                className="primary-button"
                type="button"
                onClick={() => {
                  setCreateVacancyError('');
                  setIsCreateVacancyModalOpen(true);
                }}
              >
                Registrar vaga
              </button>
            </div>

            {isCreateVacancyModalOpen ? (
              <div className="panel recruiter-inline-form" role="region" aria-label="Registrar vaga">
                <div className="panel-heading">
                  <div><h3>Registrar vaga</h3><p>Publique uma nova oportunidade para receber candidatos.</p></div>
                  <button className="secondary-button" type="button" onClick={() => setIsCreateVacancyModalOpen(false)}>
                    Fechar
                  </button>
                </div>
                <form className="form" onSubmit={handleCreateVacancy}>
                  {createVacancyError ? <div className="alert error">{createVacancyError}</div> : null}
                    <label><span>Título</span>
                    <input type="text" value={vacancyForm.title} required
                      onChange={(e) => setVacancyForm((c) => ({ ...c, title: e.target.value }))} />
                  </label>
                    <label><span>Descrição</span>
                    <textarea rows={5} value={vacancyForm.description} required
                      onChange={(e) => setVacancyForm((c) => ({ ...c, description: e.target.value }))} />
                  </label>
                    <label><span>Localização</span>
                    <input type="text" value={vacancyForm.location} required
                        list="location-suggestions"
                        autoComplete="address-level2"
                        placeholder="Ex.: São Paulo, SP"
                      onChange={(e) => setVacancyForm((c) => ({ ...c, location: e.target.value }))} />
                      <datalist id="location-suggestions">
                        {LOCATION_SUGGESTIONS.map((location) => (
                          <option key={location} value={location} />
                        ))}
                      </datalist>
                  </label>
                  <label><span>Modelo de trabalho</span>
                    <select value={vacancyForm.workModel}
                      onChange={(e) => setVacancyForm((c) => ({ ...c, workModel: e.target.value }))}>
                        <option>Remoto</option><option>Híbrido</option><option>Presencial</option>
                    </select>
                  </label>
                  <label>
                    <span>Linguagens / tecnologias</span>
                    <div className="tech-selector-grid">
                      {LANGUAGE_OPTIONS.map((language) => {
                        const selected = vacancyForm.technologies.includes(language);

                        return (
                          <button
                            key={language}
                            className={`tech-selector-item${selected ? ' selected' : ''}`}
                            type="button"
                            onClick={() => {
                              setVacancyForm((current) => {
                                const alreadySelected = current.technologies.includes(language);
                                return {
                                  ...current,
                                  technologies: alreadySelected
                                    ? current.technologies.filter((item) => item !== language)
                                    : [...current.technologies, language],
                                };
                              });
                            }}
                          >
                            <span className="tech-selector-item-icon">{getTechnologyIcon(language)}</span>
                            <span>{selected ? '✓ ' : ''}{language}</span>
                          </button>
                        );
                      })}
                    </div>
                  </label>
                  <div className="modal-actions">
                    <button className="secondary-button" type="button" onClick={() => setIsCreateVacancyModalOpen(false)}>
                      Cancelar
                    </button>
                    <button className="primary-button" type="submit" disabled={isCreating}>
                      {isCreating ? 'Salvando...' : 'Cadastrar vaga'}
                    </button>
                  </div>
                </form>
              </div>
            ) : null}

            <div className="list recruiter-vacancy-list">
              {myVacancies.length === 0 && <p className="muted">Nenhuma vaga publicada ainda.</p>}
              {myVacancies.map((v) => {
                const lines = v.description.split('\n').filter((line) => line.trim());
                const techLine = lines.find((line) => line.toLowerCase().includes('tecnologia'));
                const techs = techLine
                  ? techLine
                      .split(':')[1]
                      ?.split(',')
                      .map((tech) => tech.trim().toLowerCase())
                      .filter(Boolean) ?? []
                  : [];

                return (
                  <div key={v.id} className="card recruiter-vacancy-card selectable-card">
                    <div className="recruiter-vacancy-header">
                      <strong>{v.title}</strong>
                      <div className="recruiter-vacancy-header-chips">
                        <span className="chip">{v.applicationsCount ?? 0} inscrito(s)</span>
                        <span className={`chip ${v.status === 'concluida' ? 'chip-muted' : ''}`}>
                          {v.status === 'concluida' ? 'Concluída' : 'Aberta'}
                        </span>
                      </div>
                    </div>
                    <span>{v.location} &middot; {v.workModel}</span>

                    {techs.length > 0 ? (
                      <div className="vacancy-techs recruiter-vacancy-techs">
                        {techs.slice(0, 6).map((tech) => (
                          <span key={`${v.id}-${tech}`} className="tech-badge" title={tech}>
                            {TECH_ICONS[tech] ?? '⚙️'} {tech}
                          </span>
                        ))}
                        {techs.length > 6 ? <span className="tech-badge-more">+{techs.length - 6}</span> : null}
                      </div>
                    ) : null}

                    <p className="vacancy-description-preview">{v.description}</p>
                    <span className="muted">Publicada em {new Date(v.createdAt).toLocaleDateString('pt-BR')}</span>

                    <div className="recruiter-vacancy-actions">
                      <button
                        className="secondary-button"
                        type="button"
                        onClick={(event) => {
                          event.stopPropagation();
                          void navigate(`/my-vacancies/${v.id}`);
                        }}
                      >
                        Ver inscritos
                      </button>
                      <button
                        className="secondary-button"
                        type="button"
                        disabled={vacancyActionLoadingId === v.id || v.status === 'concluida'}
                        onClick={(event) => {
                          event.stopPropagation();
                          void handleConcludeVacancy(v.id);
                        }}
                      >
                        {vacancyActionLoadingId === v.id ? 'Salvando...' : 'Concluir vaga'}
                      </button>
                      <button
                        className="secondary-button danger"
                        type="button"
                        disabled={vacancyActionLoadingId === v.id}
                        onClick={(event) => {
                          event.stopPropagation();
                          handleOpenDeleteModal(v.id, v.title);
                        }}
                      >
                        Excluir
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          </article>
        )}

        {showApplications && (
          <article className={`panel${!section ? '' : ' panel-wide'}`}>
            <div className="panel-heading">
              <div><h2>Minhas candidaturas</h2><p>Histórico das vagas em que você se inscreveu.</p></div>
            </div>

            <div className="application-filters">
              <input
                type="text"
                value={applicationSearch}
                placeholder="Buscar por vaga, local ou descrição"
                onChange={(e) => setApplicationSearch(e.target.value)}
              />
              <select
                value={applicationStatusFilter}
                onChange={(e) => setApplicationStatusFilter(e.target.value as 'todos' | (typeof applicationStages)[number])}
              >
                <option value="todos">Todas as etapas</option>
                {applicationStages.map((status) => (
                  <option key={status} value={status}>{stageLabels[status]}</option>
                ))}
              </select>
            </div>

            <div className="application-stats-grid">
              <div className="application-stat-card">
                <span className="application-stat-label">Total</span>
                <strong>{applicationStats.total}</strong>
              </div>
              <div className="application-stat-card in-progress">
                <span className="application-stat-label">Em andamento</span>
                <strong>{applicationStats.inProgress}</strong>
              </div>
              <div className="application-stat-card approved">
                <span className="application-stat-label">Aprovadas</span>
                <strong>{applicationStats.approved}</strong>
              </div>
              <div className="application-stat-card rejected">
                <span className="application-stat-label">Reprovadas</span>
                <strong>{applicationStats.rejected}</strong>
              </div>
            </div>

            <div className="list compact-list">
              {applications.length === 0 && <p className="muted">Você ainda não se candidatou a vagas.</p>}
              {applications.length > 0 && filteredApplications.length === 0 && (
                <p className="muted">Nenhuma candidatura encontrada com os filtros atuais.</p>
              )}
              {filteredApplications.map((app) => {
                const statusKey = (applicationStages.includes(app.status as typeof applicationStages[number])
                  ? app.status
                  : 'aplicado') as (typeof applicationStages)[number];
                const stageIndex = applicationStages.indexOf(statusKey);
                const progress = Math.max(0, Math.round(((stageIndex + 1) / applicationStages.length) * 100));

                const lines = app.vacancy.description.split('\n').filter((line) => line.trim());
                const techLine = lines.find((line) => line.toLowerCase().includes('tecnologia'));
                const experienciaLine = lines.find((line) => line.toLowerCase().includes('experiencia'));
                const salarioLine = lines.find((line) => line.toLowerCase().includes('salario'));

                const techs = techLine
                  ? techLine
                      .split(':')[1]
                      ?.split(',')
                      .map((item) => item.trim().toLowerCase())
                      .filter(Boolean) ?? []
                  : [];

                const hashtags = techs.map((tech) => {
                  const normalized = tech
                    .replace(/\s+/g, '')
                    .replace(/\+/g, 'plus')
                    .replace(/#/g, '')
                    .replace(/\./g, '')
                    .toLowerCase();

                  return normalized === 'go' ? 'golang' : normalized;
                });

                const summary = lines[0] ?? '';
                const experience = experienciaLine?.split(':')[1]?.trim() ?? '';
                const salary = salarioLine?.split(':')[1]?.trim() ?? '';

                return (
                  <div className="card compact-card application-card" key={app.id}>
                    <div className="application-head">
                      <strong>{app.vacancy.title}</strong>
                      <span className={`chip application-status-chip status-${statusKey}`}>
                        {stageLabels[statusKey] ?? app.status}
                      </span>
                    </div>

                    <span>{app.vacancy.location} &middot; {app.vacancy.workModel}</span>
                    <div className="application-progress-wrap">
                      <div className="application-progress-track">
                        <div className={`application-progress-fill status-${statusKey}`} style={{ width: `${progress}%` }} />
                      </div>
                      <div className="application-progress-meta">
                        <span>{stageDescriptions[statusKey]}</span>
                        <strong>{progress}%</strong>
                      </div>
                    </div>

                    <p className="application-summary">{summary}</p>

                    {techs.length > 0 && (
                      <div className="vacancy-techs">
                        {techs.slice(0, 5).map((tech) => (
                          <span className="tech-badge" key={`${app.id}-${tech}`}>{tech}</span>
                        ))}
                      </div>
                    )}

                    {hashtags.length > 0 && (
                      <div className="vacancy-hashtags">
                        {hashtags.slice(0, 6).map((tag) => (
                          <span className="hashtag-badge" key={`${app.id}-${tag}`}>#{tag}</span>
                        ))}
                      </div>
                    )}

                    <div className="application-meta">
                      {experience ? <span className="meta-item">📚 {experience}</span> : null}
                      {salary ? <span className="meta-item">💰 {salary}</span> : null}
                      <span className="meta-item">🗓️ Candidatura em {new Date(app.createdAt).toLocaleDateString('pt-BR')}</span>
                      <span className="meta-item">🕒 Atualizado em {new Date(app.updatedAt).toLocaleDateString('pt-BR')} {new Date(app.updatedAt).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}</span>
                      <span className="muted">Recrutador: {app.vacancy.createdBy.email}</span>
                    </div>

                    <div className="application-actions">
                      <Link className="secondary-button vacancy-details-link" to={`/vacancies/${app.vacancy.id}`}>
                        Ver vaga completa
                      </Link>
                    </div>
                  </div>
                );
              })}
            </div>
          </article>
        )}

      </div>

      {vacancyToDelete ? (
        <div className="modal-backdrop" role="presentation" onClick={() => setVacancyToDelete(null)}>
          <div className="modal-card delete-confirm-modal" role="dialog" aria-modal="true" aria-label="Confirmar exclusão de vaga" onClick={(e) => e.stopPropagation()}>
            <div className="delete-confirm-header">
              <span className="delete-confirm-icon" aria-hidden="true">⚠️</span>
              <h3>Confirmar exclusão</h3>
            </div>

            <p className="delete-confirm-message">
              Você está prestes a excluir a vaga <strong>{vacancyToDelete.title}</strong>.
              Essa ação remove também as candidaturas vinculadas e não pode ser desfeita.
            </p>

            <div className="modal-actions">
              <button
                className="secondary-button"
                type="button"
                onClick={() => setVacancyToDelete(null)}
                disabled={vacancyActionLoadingId === vacancyToDelete.id}
              >
                Cancelar
              </button>
              <button
                className="secondary-button danger"
                type="button"
                onClick={() => void handleDeleteVacancy(vacancyToDelete.id)}
                disabled={vacancyActionLoadingId === vacancyToDelete.id}
              >
                {vacancyActionLoadingId === vacancyToDelete.id ? 'Excluindo...' : 'Excluir vaga'}
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}
