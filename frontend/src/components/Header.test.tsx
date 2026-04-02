import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { Header } from './Header';

const { mockNavigate, mockLogout, mockUseAuth } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockLogout: vi.fn(),
  mockUseAuth: vi.fn(),
}));

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom');
  return {
    ...actual,
    useNavigate: () => mockNavigate,
  };
});

describe('Header', () => {
  beforeEach(() => {
    mockNavigate.mockReset();
    mockLogout.mockReset();
    mockUseAuth.mockReset();
  });

  it('renders dynamic title by route and toggles mobile menu button', async () => {
    const user = userEvent.setup();
    const onMenuToggle = vi.fn();

    mockUseAuth.mockReturnValue({
      user: { email: 'person@mail.com' },
      logout: mockLogout,
    });

    render(
      <MemoryRouter initialEntries={['/vacancies/10']}>
        <Routes>
          <Route path="/vacancies/:id" element={<Header onMenuToggle={onMenuToggle} showMenuButton />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(screen.getByRole('heading', { name: 'Detalhes da Vaga' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Abrir ou fechar menu' }));
    expect(onMenuToggle).toHaveBeenCalled();
  });

  it('opens user menu and handles profile and logout actions', async () => {
    const user = userEvent.setup();
    mockUseAuth.mockReturnValue({
      user: { email: 'person@mail.com', fullName: 'Person Name' },
      logout: mockLogout,
    });

    render(
      <MemoryRouter>
        <Header onMenuToggle={vi.fn()} showMenuButton={false} />
      </MemoryRouter>,
    );

    await user.click(screen.getByRole('button', { name: /Person Name/i }));
    await user.click(screen.getByRole('button', { name: 'Gerenciar meus dados' }));
    expect(mockNavigate).toHaveBeenCalledWith('/my-profile');

    await user.click(screen.getByRole('button', { name: /Person Name/i }));
    await user.click(screen.getByRole('button', { name: 'Deslogar' }));

    await waitFor(() => {
      expect(mockLogout).toHaveBeenCalled();
      expect(mockNavigate).toHaveBeenCalledWith('/login');
    });
  });
});
