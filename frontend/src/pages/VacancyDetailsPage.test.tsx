import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { VacancyDetailsPage } from './VacancyDetailsPage';

const { mockUseAuth, mockApiGet, mockApiPost } = vi.hoisted(() => ({
  mockUseAuth: vi.fn(),
  mockApiGet: vi.fn(),
  mockApiPost: vi.fn(),
}));

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

vi.mock('../lib/api', () => ({
  api: {
    get: mockApiGet,
    post: mockApiPost,
  },
}));

describe('VacancyDetailsPage', () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
    mockApiGet.mockReset();
    mockApiPost.mockReset();
  });

  it('loads vacancy details and allows candidate apply', async () => {
    const user = userEvent.setup();

    mockUseAuth.mockReturnValue({
      user: { id: 77, email: 'candidate@mail.com', role: 'candidate' },
    });

    mockApiGet.mockImplementation((url: string) => {
      if (url.startsWith('/vacancies/')) {
        return Promise.resolve({
          data: {
            vacancy: {
              id: 10,
              title: 'Go Developer',
              description: 'Descrição principal\n\nTecnologias: Go, React',
              location: 'Remoto',
              workModel: 'remoto',
              createdAt: '2026-04-01T00:00:00Z',
              createdBy: { id: 9, email: 'recruiter@mail.com' },
            },
          },
        });
      }

      return Promise.resolve({ data: { applications: [] } });
    });

    mockApiPost.mockResolvedValue({ data: {} });

    render(
      <MemoryRouter initialEntries={['/vacancies/10']}>
        <Routes>
          <Route path="/vacancies/:id" element={<VacancyDetailsPage />} />
        </Routes>
      </MemoryRouter>,
    );

    await screen.findByRole('heading', { name: 'Go Developer' });
    expect(screen.getByText('#golang')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Candidatar-se' }));

    await waitFor(() => {
      expect(mockApiPost).toHaveBeenCalledWith('/vacancies/10/apply');
    });

    expect(screen.getByText('Candidatura enviada com sucesso.')).toBeInTheDocument();
  });
});
