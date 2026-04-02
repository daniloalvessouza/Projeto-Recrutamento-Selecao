import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { HomePage } from './HomePage';

const { mockUseAuth } = vi.hoisted(() => ({
  mockUseAuth: vi.fn(),
}));

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

describe('HomePage', () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
  });

  it('shows candidate sections for candidate role', () => {
    mockUseAuth.mockReturnValue({ user: { role: 'candidate' } });

    render(
      <MemoryRouter>
        <HomePage />
      </MemoryRouter>,
    );

    expect(screen.getByText('Escolha uma area para continuar')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Ver vagas/i })).toHaveAttribute('href', '/vacancies');
    expect(screen.getByRole('link', { name: /Ver candidaturas/i })).toHaveAttribute('href', '/my-applications');
  });

  it('shows recruiter section for recruiter role', () => {
    mockUseAuth.mockReturnValue({ user: { role: 'recruiter' } });

    render(
      <MemoryRouter>
        <HomePage />
      </MemoryRouter>,
    );

    expect(screen.getByRole('link', { name: /Gerenciar vagas/i })).toHaveAttribute('href', '/my-vacancies');
    expect(screen.queryByRole('link', { name: /Ver candidaturas/i })).not.toBeInTheDocument();
  });
});
