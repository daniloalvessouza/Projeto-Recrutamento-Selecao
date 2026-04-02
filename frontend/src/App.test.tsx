import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import App from './App';

const { mockUseAuth } = vi.hoisted(() => ({
  mockUseAuth: vi.fn(),
}));

vi.mock('./contexts/AuthContext', () => ({
  useAuth: () => mockUseAuth(),
}));

vi.mock('./components/ProtectedRoute', () => ({
  ProtectedRoute: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

vi.mock('./components/PublicOnlyRoute', () => ({
  PublicOnlyRoute: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

vi.mock('./components/AppShell', () => ({
  AppShell: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}));

vi.mock('./pages/LoginPage', () => ({ LoginPage: () => <div>LoginPage</div> }));
vi.mock('./pages/RegisterPage', () => ({ RegisterPage: () => <div>RegisterPage</div> }));
vi.mock('./pages/ForgotPasswordPage', () => ({ ForgotPasswordPage: () => <div>ForgotPasswordPage</div> }));
vi.mock('./pages/HomePage', () => ({ HomePage: () => <div>HomePage</div> }));
vi.mock('./pages/DashboardPage', () => ({ DashboardPage: ({ section }: { section?: string }) => <div>Dashboard:{section ?? 'none'}</div> }));
vi.mock('./pages/ProfilePage', () => ({ ProfilePage: () => <div>ProfilePage</div> }));
vi.mock('./pages/RecruiterAnalyticsPage', () => ({ RecruiterAnalyticsPage: () => <div>RecruiterAnalyticsPage</div> }));
vi.mock('./pages/RecruiterVacancyDetailsPage', () => ({ RecruiterVacancyDetailsPage: () => <div>RecruiterVacancyDetailsPage</div> }));
vi.mock('./pages/VacancyDetailsPage', () => ({ VacancyDetailsPage: () => <div>VacancyDetailsPage</div> }));

describe('App routes', () => {
  beforeEach(() => {
    mockUseAuth.mockReset();
  });

  it('renders public login route', () => {
    mockUseAuth.mockReturnValue({ user: null });

    render(
      <MemoryRouter initialEntries={['/login']}>
        <App />
      </MemoryRouter>,
    );

    expect(screen.getByText('LoginPage')).toBeInTheDocument();
  });

  it('renders candidate vacancies dashboard route', () => {
    mockUseAuth.mockReturnValue({ user: { role: 'candidate' } });

    render(
      <MemoryRouter initialEntries={['/vacancies']}>
        <App />
      </MemoryRouter>,
    );

    expect(screen.getByText('Dashboard:vacancies')).toBeInTheDocument();
  });

  it('renders recruiter analytics route', () => {
    mockUseAuth.mockReturnValue({ user: { role: 'recruiter' } });

    render(
      <MemoryRouter initialEntries={['/analytics']}>
        <App />
      </MemoryRouter>,
    );

    expect(screen.getByText('RecruiterAnalyticsPage')).toBeInTheDocument();
  });
});
