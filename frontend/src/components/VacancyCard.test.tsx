import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';

import { VacancyCard } from './VacancyCard';

const baseVacancy = {
  id: 10,
  title: 'Backend Go Engineer',
  description: 'Projeto em crescimento\nTecnologias: Go, React, PostgreSQL\nExperiencia: 3 anos\nSalario: 12k',
  location: 'São Paulo, SP',
  workModel: 'remoto',
  createdAt: '2026-04-01T00:00:00Z',
  createdBy: {
    id: 55,
    email: 'recruiter@mail.com',
  },
};

describe('VacancyCard', () => {
  it('renders main vacancy details and tech hashtags', () => {
    render(
      <MemoryRouter>
        <VacancyCard
          vacancy={baseVacancy}
          isApplied={false}
          isMine={false}
          isApplying={false}
          viewerRole="candidate"
          onApply={vi.fn()}
        />
      </MemoryRouter>,
    );

    expect(screen.getByText('Backend Go Engineer')).toBeInTheDocument();
    expect(screen.getByText(/#golang/i)).toBeInTheDocument();
    expect(screen.getByText(/#react/i)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ver detalhes' })).toHaveAttribute('href', '/vacancies/10');
  });

  it('calls onApply for candidate users', async () => {
    const user = userEvent.setup();
    const onApply = vi.fn();

    render(
      <MemoryRouter>
        <VacancyCard
          vacancy={baseVacancy}
          isApplied={false}
          isMine={false}
          isApplying={false}
          viewerRole="candidate"
          onApply={onApply}
        />
      </MemoryRouter>,
    );

    await user.click(screen.getByRole('button', { name: /candidatar-se/i }));
    expect(onApply).toHaveBeenCalledWith(10);
  });
});
