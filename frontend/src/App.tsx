import { Navigate, Route, Routes } from 'react-router-dom';

import { AppShell } from './components/AppShell';
import { ProtectedRoute } from './components/ProtectedRoute';
import { PublicOnlyRoute } from './components/PublicOnlyRoute';
import { useAuth } from './contexts/AuthContext';
import { DashboardPage } from './pages/DashboardPage';
import { ForgotPasswordPage } from './pages/ForgotPasswordPage';
import { HomePage } from './pages/HomePage';
import { LoginPage } from './pages/LoginPage';
import { ProfilePage } from './pages/ProfilePage';
import { RecruiterAnalyticsPage } from './pages/RecruiterAnalyticsPage';
import { RecruiterVacancyDetailsPage } from './pages/RecruiterVacancyDetailsPage';
import { RegisterPage } from './pages/RegisterPage';
import { VacancyDetailsPage } from './pages/VacancyDetailsPage';

function App() {
  const { user } = useAuth();
  const role = user?.role;

  return (
    <Routes>
      <Route
        path="/login"
        element={
          <PublicOnlyRoute>
            <LoginPage />
          </PublicOnlyRoute>
        }
      />
      <Route
        path="/forgot-password"
        element={
          <PublicOnlyRoute>
            <ForgotPasswordPage />
          </PublicOnlyRoute>
        }
      />
      <Route
        path="/register"
        element={
          <PublicOnlyRoute>
            <RegisterPage />
          </PublicOnlyRoute>
        }
      />
      <Route
        path="/*"
        element={
          <ProtectedRoute>
            <AppShell>
              <Routes>
                <Route path="/" element={<HomePage />} />
                <Route
                  path="/vacancies"
                  element={
                    role === 'candidate'
                      ? <DashboardPage section="vacancies" />
                      : <Navigate to="/my-vacancies" replace />
                  }
                />
                <Route path="/vacancies/:id" element={<VacancyDetailsPage />} />
                <Route path="/my-profile" element={<ProfilePage />} />
                <Route
                  path="/my-vacancies"
                  element={
                    role === 'recruiter'
                      ? <DashboardPage section="my-vacancies" />
                      : <Navigate to="/" replace />
                  }
                />
                <Route
                  path="/analytics"
                  element={
                    role === 'recruiter'
                      ? <RecruiterAnalyticsPage />
                      : <Navigate to="/" replace />
                  }
                />
                <Route
                  path="/my-vacancies/:id"
                  element={
                    role === 'recruiter'
                      ? <RecruiterVacancyDetailsPage />
                      : <Navigate to="/" replace />
                  }
                />
                <Route
                  path="/my-applications"
                  element={
                    role === 'candidate'
                      ? <DashboardPage section="my-applications" />
                      : <Navigate to="/" replace />
                  }
                />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Routes>
            </AppShell>
          </ProtectedRoute>
        }
      />
    </Routes>
  );
}

export default App;