import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { RecruiterVacancyDetailsPage } from './RecruiterVacancyDetailsPage';

const { mockApiGet, mockApiPatch } = vi.hoisted(() => ({
  mockApiGet: vi.fn(),
  mockApiPatch: vi.fn(),
}));

vi.mock('../lib/api', () => ({
  api: {
    get: mockApiGet,
    patch: mockApiPatch,
  },
}));

describe('RecruiterVacancyDetailsPage', () => {
  beforeEach(() => {
    mockApiGet.mockReset();
    mockApiPatch.mockReset();
  });

  it('loads vacancy, updates stage and navigates candidate modal', async () => {
    const user = userEvent.setup();

    mockApiGet.mockImplementation((url: string) => {
      if (url.startsWith('/vacancies/')) {
        return Promise.resolve({
          data: {
            vacancy: {
              id: 15,
              title: 'Senior React Developer',
              description: 'Tecnologias: React, TypeScript\nExperiencia minima: 3 anos',
              location: 'São Paulo',
              workModel: 'hibrido',
              createdAt: '2026-04-01T00:00:00Z',
              createdBy: { id: 1, email: 'recruiter@mail.com' },
            },
          },
        });
      }

      return Promise.resolve({
        data: {
          applications: [
            {
              id: 99,
              status: 'triagem',
              createdAt: '2026-04-01T00:00:00Z',
              updatedAt: '2026-04-01T00:00:00Z',
              candidate: { id: 2, email: 'candidate@mail.com', fullName: 'Candidate One', skills: 'React, TypeScript', experienceYears: 4 },
              vacancy: {
                id: 15,
                title: 'Senior React Developer',
                description: 'Tecnologias: React, TypeScript\nExperiencia minima: 3 anos',
                location: 'São Paulo',
                workModel: 'hibrido',
                createdAt: '2026-04-01T00:00:00Z',
                createdBy: { id: 1, email: 'recruiter@mail.com' },
              },
            },
            {
              id: 100,
              status: 'aplicado',
              createdAt: '2026-04-02T00:00:00Z',
              updatedAt: '2026-04-02T00:00:00Z',
              candidate: { id: 3, email: 'candidate2@mail.com', fullName: 'Candidate Two', skills: 'React', experienceYears: 2 },
              vacancy: {
                id: 15,
                title: 'Senior React Developer',
                description: 'Tecnologias: React, TypeScript\nExperiencia minima: 3 anos',
                location: 'São Paulo',
                workModel: 'hibrido',
                createdAt: '2026-04-01T00:00:00Z',
                createdBy: { id: 1, email: 'recruiter@mail.com' },
              },
            },
          ],
        },
      });
    });
    mockApiPatch.mockResolvedValue({ data: {} });

    render(
      <MemoryRouter initialEntries={['/my-vacancies/15']}>
        <Routes>
          <Route path="/my-vacancies/:id" element={<RecruiterVacancyDetailsPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(await screen.findByRole('heading', { name: 'Senior React Developer' })).toBeInTheDocument();
    expect(screen.getByText('Candidatos inscritos')).toBeInTheDocument();
    expect(screen.getByText('Candidate One')).toBeInTheDocument();

    await user.selectOptions(screen.getAllByRole('combobox')[0], 'entrevista');

    await waitFor(() => {
      expect(mockApiPatch).toHaveBeenCalledWith('/applications/99/status', { status: 'entrevista' });
    });

    await user.click(screen.getByRole('button', { name: /Abrir detalhes de Candidate One/i }));
    expect(screen.getByRole('dialog', { name: 'Detalhes do candidato' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Proximo candidato/i }));
    expect(screen.getByRole('heading', { name: 'Candidate Two' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Anterior candidato/i }));
    expect(screen.getByRole('heading', { name: 'Candidate One' })).toBeInTheDocument();
  });
});
