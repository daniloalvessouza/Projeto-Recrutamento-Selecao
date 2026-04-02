import { AxiosError } from 'axios';
import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';

import { api } from '../lib/api';
import type { RecruiterDashboardMetrics } from '../types';

const emptyMetrics: RecruiterDashboardMetrics = {
  kpis: {
    totalVacancies: 0,
    totalApplications: 0,
  },
  funnel: [],
  byVacancy: [],
  timelineDays: [],
};

const getMaxCount = <T,>(items: T[], getValue: (item: T) => number) => items.reduce((max, item) => {
  const value = getValue(item);
  return value > max ? value : max;
}, 1);

export function RecruiterAnalyticsPage() {
  const [metrics, setMetrics] = useState<RecruiterDashboardMetrics>(emptyMetrics);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    const run = async () => {
      setIsLoading(true);
      setError('');
      try {
        const res = await api.get<RecruiterDashboardMetrics>('/users/me/dashboard');
        setMetrics(res.data);
      } catch (err) {
        setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao carregar analytics.') : 'Erro ao carregar analytics.');
      } finally {
        setIsLoading(false);
      }
    };

    void run();
  }, []);

  const maxFunnel = useMemo(() => getMaxCount(metrics.funnel, (item) => item.count), [metrics.funnel]);

  const maxByVacancy = useMemo(() => getMaxCount(metrics.byVacancy, (item) => item.count), [metrics.byVacancy]);

  const maxTimeline = useMemo(() => getMaxCount(metrics.timelineDays, (item) => item.count), [metrics.timelineDays]);

  const approvedCount = metrics.funnel.find((item) => item.status === 'aprovado')?.count ?? 0;
  const offerCount = metrics.funnel.find((item) => item.status === 'oferta')?.count ?? 0;

  const approvalRate = metrics.kpis.totalApplications > 0
    ? Math.round((approvedCount / metrics.kpis.totalApplications) * 100)
    : 0;

  const offerRate = metrics.kpis.totalApplications > 0
    ? Math.round((offerCount / metrics.kpis.totalApplications) * 100)
    : 0;

  return (
    <div className="dashboard-content recruiter-analytics-page">
      <article className="panel panel-wide">
        <div className="panel-heading">
          <div>
            <h2>Dashboard de Recrutamento</h2>
            <p>Visão rápida do funil, vagas com mais inscritos e evolução recente.</p>
          </div>
          <Link className="secondary-button" to="/my-vacancies">
            Ver vagas
          </Link>
        </div>
      </article>

      {error ? <div className="alert error">{error}</div> : null}

      <section className="analytics-kpis-grid">
        <article className="panel analytics-kpi-card">
          <span className="muted">Total de vagas</span>
          <strong>{metrics.kpis.totalVacancies}</strong>
        </article>

        <article className="panel analytics-kpi-card">
          <span className="muted">Total de candidaturas</span>
          <strong>{metrics.kpis.totalApplications}</strong>
        </article>

        <article className="panel analytics-kpi-card">
          <span className="muted">Taxa de oferta</span>
          <strong>{offerRate}%</strong>
        </article>

        <article className="panel analytics-kpi-card">
          <span className="muted">Taxa de aprovação</span>
          <strong>{approvalRate}%</strong>
        </article>
      </section>

      <section className="analytics-grid">
        <article className="panel">
          <div className="panel-heading">
            <div>
              <h3>Funil por etapa</h3>
              <p>Volume de candidatos em cada status.</p>
            </div>
          </div>

          {isLoading ? <p className="muted">Carregando funil...</p> : null}
          {!isLoading && metrics.funnel.length === 0 ? <p className="muted">Sem dados no funil.</p> : null}

          <div className="analytics-bars-list">
            {metrics.funnel.map((item) => (
              <div key={item.status} className="analytics-bar-row">
                <div className="analytics-bar-meta">
                  <span>{item.label}</span>
                  <strong>{item.count}</strong>
                </div>
                <div className="analytics-bar-track">
                  <div
                    className="analytics-bar-fill"
                    style={{ width: `${Math.max(6, Math.round((item.count / maxFunnel) * 100))}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        </article>

        <article className="panel">
          <div className="panel-heading">
            <div>
              <h3>Top vagas por inscritos</h3>
              <p>As vagas com maior número de candidaturas.</p>
            </div>
          </div>

          {isLoading ? <p className="muted">Carregando vagas...</p> : null}
          {!isLoading && metrics.byVacancy.length === 0 ? <p className="muted">Sem candidaturas ainda.</p> : null}

          <div className="analytics-bars-list">
            {metrics.byVacancy.map((item) => (
              <div key={item.vacancyId} className="analytics-bar-row">
                <div className="analytics-bar-meta">
                  <span className="analytics-vacancy-label" title={item.title}>{item.title}</span>
                  <strong>{item.count}</strong>
                </div>
                <div className="analytics-bar-track">
                  <div
                    className="analytics-bar-fill vacancy"
                    style={{ width: `${Math.max(8, Math.round((item.count / maxByVacancy) * 100))}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        </article>

        <article className="panel panel-wide">
          <div className="panel-heading">
            <div>
              <h3>Evolução de candidaturas (7 dias)</h3>
              <p>Entrada de candidatos por dia.</p>
            </div>
          </div>

          {isLoading ? <p className="muted">Carregando série temporal...</p> : null}
          {!isLoading && metrics.timelineDays.length === 0 ? <p className="muted">Sem movimentação recente.</p> : null}

          <div className="analytics-timeline">
            {metrics.timelineDays.map((item) => {
              const normalized = maxTimeline > 0 ? item.count / maxTimeline : 0;
              const heightPercent = Math.max(8, Math.round(normalized * 100));
              const dayLabel = new Date(item.day).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' });

              return (
                <div key={item.day} className="analytics-timeline-item">
                  <span className="analytics-timeline-value">{item.count}</span>
                  <div className="analytics-timeline-bar-track">
                    <div className="analytics-timeline-bar-fill" style={{ height: `${heightPercent}%` }} />
                  </div>
                  <span className="analytics-timeline-day">{dayLabel}</span>
                </div>
              );
            })}
          </div>
        </article>
      </section>
    </div>
  );
}
