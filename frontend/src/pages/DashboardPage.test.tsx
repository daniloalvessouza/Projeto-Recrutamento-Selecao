import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { DashboardPage } from './DashboardPage';

const { mockUseAuth, mockApiGet, mockApiPost, mockApiPatch, mockApiDelete } = vi.hoisted(() => ({
  mockUseAuth: vi.fn(),
  mockApiGet: vi.fn(),
  mockApiPost: vi.fn(),
  mockApiPatch: vi.fn(),
  mockApiDelete: vi.fn(),
}));

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

vi.mock('../lib/api', () => ({
  api: {
    get: mockApiGet,
    post: mockApiPost,
    patch: mockApiPatch,
    delete: mockApiDelete,
  },
}));

vi.mock('../components/VacancyCard', () => ({
  VacancyCard: ({ vacancy, onApply }: { vacancy: { id: number; title: string }; onApply: (id: number) => void }) => (
    <div>
      <span>{vacancy.title}</span>
      <button type="button" onClick={() => onApply(vacancy.id)}>Aplicar {vacancy.id}</button>
    </div>
  ),
}));

describe('DashboardPage', () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
    mockApiGet.mockReset();
    mockApiPost.mockReset();
    mockApiPatch.mockReset();
    mockApiDelete.mockReset();
  });

  it('renders candidate vacancies, applies and paginates', async () => {
    const user = userEvent.setup();
    mockUseAuth.mockReturnValue({ user: { role: 'candidate' } });
    mockApiGet.mockResolvedValue({
      data: {
        vacancies: [
          {
            id: 1,
            title: 'Go Backend',
            description: 'Desc',
            location: 'Remoto',
            workModel: 'remoto',
            createdAt: '2026-01-01',
            createdBy: { id: 2, email: 'recruiter@mail.com' },
          },
        ],
        pagination: { page: 1, pageSize: 6, total: 12, totalPages: 2 },
      },
    });
    mockApiPost.mockResolvedValue({ data: {} });

    render(
      <MemoryRouter>
        <DashboardPage section="vacancies" />
      </MemoryRouter>,
    );

    expect(await screen.findByRole('heading', { name: 'Busca de vagas' })).toBeInTheDocument();
    expect(screen.getByText('Go Backend')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Aplicar 1' }));

    await waitFor(() => {
      expect(mockApiPost).toHaveBeenCalledWith('/vacancies/1/apply');
      expect(screen.getByText('Candidatura enviada com sucesso.')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Proxima/i }));

    await waitFor(() => {
      expect(mockApiGet).toHaveBeenCalledWith('/vacancies', expect.objectContaining({
        params: expect.objectContaining({ page: 2 }),
      }));
    });
  });

  it('handles recruiter flows: create, conclude and delete vacancy', async () => {
    const user = userEvent.setup();
    mockUseAuth.mockReturnValue({ user: { id: 1, role: 'recruiter' } });
    mockApiGet.mockResolvedValue({
      data: {
        vacancies: [
          {
            id: 2,
            title: 'React Frontend',
            description: 'Tecnologias: React, TypeScript\n\nDescrição da vaga',
            location: 'Híbrido',
            workModel: 'hibrido',
            status: 'aberta',
            applicationsCount: 3,
            createdAt: '2026-01-01',
            createdBy: { id: 1, email: 'recruiter@mail.com' },
          },
        ],
      },
    });
    mockApiPost.mockResolvedValue({ data: {} });
    mockApiPatch.mockResolvedValue({ data: {} });
    mockApiDelete.mockResolvedValue({ data: {} });

    render(
      <MemoryRouter>
        <DashboardPage section="my-vacancies" />
      </MemoryRouter>,
    );

    expect(await screen.findByRole('heading', { name: 'Vagas cadastradas' })).toBeInTheDocument();
    expect(screen.getByText('React Frontend')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Registrar vaga' }));
    await user.type(screen.getByRole('textbox', { name: 'Título' }), 'Nova vaga QA');
    await user.type(screen.getByRole('textbox', { name: 'Descrição' }), 'Descrição completa');
    await user.type(screen.getByRole('combobox', { name: 'Localização' }), 'Remoto');
    await user.click(screen.getByText('TypeScript').closest('button') as HTMLButtonElement);
    await user.click(screen.getByRole('button', { name: 'Cadastrar vaga' }));

    await waitFor(() => {
      expect(mockApiPost).toHaveBeenCalledWith('/vacancies', expect.objectContaining({
        title: 'Nova vaga QA',
      }));
      expect(screen.getByText('Vaga criada com sucesso.')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: 'Concluir vaga' }));
    await waitFor(() => {
      expect(mockApiPatch).toHaveBeenCalledWith('/vacancies/2/status', { status: 'concluida' });
    });

    await user.click(screen.getByRole('button', { name: 'Excluir' }));
    await user.click(screen.getByRole('button', { name: 'Excluir vaga' }));

    await waitFor(() => {
      expect(mockApiDelete).toHaveBeenCalledWith('/vacancies/2');
      expect(screen.getByText('Vaga excluída com sucesso.')).toBeInTheDocument();
    });
  });

  it('renders and filters my applications section', async () => {
    const user = userEvent.setup();
    mockUseAuth.mockReturnValue({ user: { role: 'candidate' } });
    mockApiGet.mockResolvedValue({
      data: {
        applications: [
          {
            id: 11,
            status: 'triagem',
            createdAt: '2026-01-01T00:00:00Z',
            updatedAt: '2026-01-02T00:00:00Z',
            candidate: { id: 7, email: 'candidate@mail.com' },
            vacancy: {
              id: 1,
              title: 'Backend Go',
              description: 'Descrição\nTecnologias: Go\nExperiencia: 2 anos\nSalario: 10k',
              location: 'Remoto',
              workModel: 'remoto',
              createdAt: '2026-01-01',
              createdBy: { id: 2, email: 'recruiter@mail.com' },
            },
          },
          {
            id: 12,
            status: 'aprovado',
            createdAt: '2026-01-01T00:00:00Z',
            updatedAt: '2026-01-03T00:00:00Z',
            candidate: { id: 7, email: 'candidate@mail.com' },
            vacancy: {
              id: 2,
              title: 'Frontend React',
              description: 'Descrição\nTecnologias: React',
              location: 'São Paulo',
              workModel: 'hibrido',
              createdAt: '2026-01-01',
              createdBy: { id: 2, email: 'recruiter@mail.com' },
            },
          },
        ],
      },
    });

    render(
      <MemoryRouter>
        <DashboardPage section="my-applications" />
      </MemoryRouter>,
    );

    expect(await screen.findByRole('heading', { name: 'Minhas candidaturas' })).toBeInTheDocument();
    expect(screen.getByText('Backend Go')).toBeInTheDocument();
    expect(screen.getByText('Frontend React')).toBeInTheDocument();

    await user.selectOptions(screen.getByRole('combobox'), 'aprovado');
    await user.type(screen.getByPlaceholderText('Buscar por vaga, local ou descrição'), 'Frontend');

    expect(screen.queryByText('Backend Go')).not.toBeInTheDocument();
    expect(screen.getByText('Frontend React')).toBeInTheDocument();
  });
});
