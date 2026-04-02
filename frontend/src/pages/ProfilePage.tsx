import { AxiosError } from 'axios';
import { FormEvent, useEffect, useMemo, useState } from 'react';

import { api } from '../lib/api';
import type { UserProfile } from '../types';

type ProfileFormState = {
  fullName: string;
  phone: string;
  location: string;
  headline: string;
  summary: string;
  skills: string;
  experienceYears: number;
  education: string;
  portfolioUrl: string;
  linkedinUrl: string;
};

const initialForm: ProfileFormState = {
  fullName: '',
  phone: '',
  location: '',
  headline: '',
  summary: '',
  skills: '',
  experienceYears: 0,
  education: '',
  portfolioUrl: '',
  linkedinUrl: '',
};

export function ProfilePage() {
  const [form, setForm] = useState<ProfileFormState>(initialForm);
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [feedback, setFeedback] = useState('');
  const [error, setError] = useState('');

  const skillTags = useMemo(
    () => form.skills.split(',').map((skill) => skill.trim()).filter(Boolean),
    [form.skills],
  );

  useEffect(() => {
    const loadProfile = async () => {
      setIsLoading(true);
      setError('');
      try {
        const response = await api.get<{ profile: UserProfile }>('/users/me/profile');
        const profile = response.data.profile;
        setForm({
          fullName: profile.fullName ?? '',
          phone: profile.phone ?? '',
          location: profile.location ?? '',
          headline: profile.headline ?? '',
          summary: profile.summary ?? '',
          skills: profile.skills ?? '',
          experienceYears: profile.experienceYears ?? 0,
          education: profile.education ?? '',
          portfolioUrl: profile.portfolioUrl ?? '',
          linkedinUrl: profile.linkedinUrl ?? '',
        });
      } catch (err) {
        setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao carregar perfil.') : 'Erro ao carregar perfil.');
      } finally {
        setIsLoading(false);
      }
    };

    void loadProfile();
  }, []);

  const handleImportLinkedin = () => {
    if (!form.linkedinUrl.trim()) {
      setError('Informe o link do LinkedIn antes de importar.');
      return;
    }

    const match = form.linkedinUrl.match(/linkedin\.com\/in\/([^/?#]+)/i);
    if (!match) {
      setError('Link do LinkedIn invalido. Use o formato linkedin.com/in/usuario.');
      return;
    }

    const slug = decodeURIComponent(match[1]);
    const formattedName = slug
      .replace(/[-_]+/g, ' ')
      .split(' ')
      .filter(Boolean)
      .map((piece) => piece.charAt(0).toUpperCase() + piece.slice(1).toLowerCase())
      .join(' ');

    setForm((current) => ({
      ...current,
      fullName: current.fullName || formattedName,
      headline: current.headline || 'Profissional em transicao para novas oportunidades',
      summary: current.summary || 'Perfil importado do LinkedIn. Edite este resumo com suas conquistas principais.',
    }));
    setError('');
    setFeedback('Dados pre-preenchidos com base no LinkedIn. Revise e salve.');
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    setFeedback('');
    setIsSaving(true);

    try {
      await api.put('/users/me/profile', form);
      setFeedback('Dados do curriculo salvos com sucesso.');
    } catch (err) {
      setError(err instanceof AxiosError ? (err.response?.data?.error ?? 'Erro ao salvar perfil.') : 'Erro ao salvar perfil.');
    } finally {
      setIsSaving(false);
    }
  };

  if (isLoading) {
    return <div className="panel"><p className="muted">Carregando seus dados...</p></div>;
  }

  return (
    <div className="profile-page">
      {feedback ? <div className="alert success">{feedback}</div> : null}
      {error ? <div className="alert error">{error}</div> : null}

      <article className="panel profile-panel">
        <div className="panel-heading">
          <div>
            <h2>Gerenciar meus dados</h2>
            <p>Complete seu curriculo para aumentar a qualidade do match com vagas.</p>
          </div>
        </div>

        <form className="profile-form" onSubmit={handleSubmit}>
          <div className="profile-grid">
            <label>
              <span>Nome completo</span>
              <input
                type="text"
                value={form.fullName}
                onChange={(e) => setForm((current) => ({ ...current, fullName: e.target.value }))}
              />
            </label>

            <label>
              <span>Telefone</span>
              <input
                type="text"
                value={form.phone}
                onChange={(e) => setForm((current) => ({ ...current, phone: e.target.value }))}
              />
            </label>

            <label>
              <span>Localizacao</span>
              <input
                type="text"
                value={form.location}
                onChange={(e) => setForm((current) => ({ ...current, location: e.target.value }))}
              />
            </label>

            <label>
              <span>Anos de experiencia</span>
              <input
                type="number"
                min={0}
                value={form.experienceYears}
                onChange={(e) => setForm((current) => ({ ...current, experienceYears: Number(e.target.value) || 0 }))}
              />
            </label>
          </div>

          <label>
            <span>Titulo profissional</span>
            <input
              type="text"
              value={form.headline}
              onChange={(e) => setForm((current) => ({ ...current, headline: e.target.value }))}
            />
          </label>

          <label>
            <span>Resumo profissional</span>
            <textarea
              rows={4}
              value={form.summary}
              onChange={(e) => setForm((current) => ({ ...current, summary: e.target.value }))}
            />
          </label>

          <label>
            <span>Skills (separadas por virgula)</span>
            <input
              type="text"
              value={form.skills}
              onChange={(e) => setForm((current) => ({ ...current, skills: e.target.value }))}
            />
          </label>

          {skillTags.length > 0 ? (
            <div className="profile-skill-tags">
              {skillTags.map((skill) => (
                <span key={skill} className="hashtag-badge">#{skill.toLowerCase().replace(/\s+/g, '')}</span>
              ))}
            </div>
          ) : null}

          <label>
            <span>Formacao</span>
            <textarea
              rows={3}
              value={form.education}
              onChange={(e) => setForm((current) => ({ ...current, education: e.target.value }))}
            />
          </label>

          <div className="profile-grid">
            <label>
              <span>Portfolio / GitHub</span>
              <input
                type="url"
                value={form.portfolioUrl}
                onChange={(e) => setForm((current) => ({ ...current, portfolioUrl: e.target.value }))}
              />
            </label>

            <label>
              <span>LinkedIn</span>
              <div className="linkedin-input-row">
                <input
                  type="url"
                  value={form.linkedinUrl}
                  onChange={(e) => setForm((current) => ({ ...current, linkedinUrl: e.target.value }))}
                  placeholder="https://www.linkedin.com/in/seu-perfil"
                />
                <button className="secondary-button" type="button" onClick={handleImportLinkedin}>
                  Importar do LinkedIn
                </button>
              </div>
            </label>
          </div>

          <div className="profile-actions">
            <button className="primary-button" type="submit" disabled={isSaving}>
              {isSaving ? 'Salvando...' : 'Salvar meus dados'}
            </button>
          </div>
        </form>
      </article>
    </div>
  );
}