import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Sidebar } from './Sidebar';

const { mockUseAuth, mockLogout } = vi.hoisted(() => ({
  mockUseAuth: vi.fn(),
  mockLogout: vi.fn(),
}));

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

describe('Sidebar', () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
    mockLogout.mockReset();
  });

  it('shows recruiter navigation items', () => {
    mockUseAuth.mockReturnValue({
      logout: mockLogout,
      user: { role: 'recruiter' },
    });

    render(
      <MemoryRouter>
        <Sidebar />
      </MemoryRouter>,
    );

    expect(screen.getByText('Analytics')).toBeInTheDocument();
    expect(screen.getByText('Minhas Vagas')).toBeInTheDocument();
    expect(screen.queryByText('Candidaturas')).not.toBeInTheDocument();
  });

  it('shows candidate navigation items', () => {
    mockUseAuth.mockReturnValue({
      logout: mockLogout,
      user: { role: 'candidate' },
    });

    render(
      <MemoryRouter>
        <Sidebar />
      </MemoryRouter>,
    );

    expect(screen.getByText('Vagas')).toBeInTheDocument();
    expect(screen.getByText('Candidaturas')).toBeInTheDocument();
    expect(screen.queryByText('Analytics')).not.toBeInTheDocument();
  });

  it('calls onClose and logout actions', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();

    mockUseAuth.mockReturnValue({
      logout: mockLogout,
      user: { role: 'candidate' },
    });

    render(
      <MemoryRouter>
        <Sidebar showCloseButton onClose={onClose} />
      </MemoryRouter>,
    );

    await user.click(screen.getByRole('button', { name: 'Fechar menu' }));
    expect(onClose).toHaveBeenCalled();

    await user.click(screen.getByRole('button', { name: /sair/i }));
    expect(mockLogout).toHaveBeenCalled();
  });
});
