import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { RecruiterAnalyticsPage } from './RecruiterAnalyticsPage';

const { mockApiGet } = vi.hoisted(() => ({
  mockApiGet: vi.fn(),
}));

vi.mock('../lib/api', () => ({
  api: {
    get: mockApiGet,
  },
}));

describe('RecruiterAnalyticsPage', () => {
  beforeEach(() => {
    mockApiGet.mockReset();
  });

  it('renders recruiter metrics and sections', async () => {
    mockApiGet.mockResolvedValue({
      data: {
        kpis: { totalVacancies: 3, totalApplications: 10 },
        funnel: [
          { status: 'aplicado', label: 'Aplicado', count: 4 },
          { status: 'oferta', label: 'Oferta', count: 2 },
          { status: 'aprovado', label: 'Aprovado', count: 1 },
        ],
        byVacancy: [{ vacancyId: 10, title: 'Go Developer', count: 6 }],
        timelineDays: [{ day: '2026-04-01', count: 2 }],
      },
    });

    render(
      <MemoryRouter>
        <RecruiterAnalyticsPage />
      </MemoryRouter>,
    );

    expect(screen.getByRole('heading', { name: 'Dashboard de Recrutamento' })).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.getByText('3')).toBeInTheDocument();
      expect(screen.getByText('10')).toBeInTheDocument();
      expect(screen.getByText('20%')).toBeInTheDocument();
      expect(screen.getByText('10%')).toBeInTheDocument();
    });

    expect(screen.getByText('Go Developer')).toBeInTheDocument();
  });
});
