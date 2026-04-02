/// <reference types="cypress" />

type UserRole = 'recruiter' | 'candidate';

interface DebugCodeResponse {
  debugCode: string;
}

interface AuthenticatedUserResponse {
  user: {
    email: string;
  };
}

interface UserProfileResponse {
  profile: {
    email: string;
    fullName?: string;
  };
}

interface DashboardResponse {
  kpis: Record<string, unknown>;
}

interface VacancySummary {
  id: number;
  status?: string;
}

interface VacancyResponse {
  vacancy: VacancySummary;
}

interface VacancyListResponse {
  vacancies: VacancySummary[];
}

interface ApplicationSummary {
  id: number;
  status?: string;
}

interface ApplicationResponse {
  application: ApplicationSummary;
}

interface ApplicationListResponse {
  applications: ApplicationSummary[];
  pagination: {
    page: number;
  };
}

describe('Backend API routes', () => {
  const unique = Date.now().toString();
  const recruiterEmail = `recruiter.${unique}@mail.com`;
  const candidateEmail = `candidate.${unique}@mail.com`;
  const pendingEmail = `pending.${unique}@mail.com`;
  const recoveryEmail = `recovery.${unique}@mail.com`;
  const password = 'Senha123';

  const apiUrl = () => Cypress.env('apiUrl') as string;
  const healthUrl = () => Cypress.env('healthUrl') as string;

  const registerVerifyAndLogin = (email: string, role: UserRole) => {
    cy.request('POST', `${apiUrl()}/auth/register`, {
      email,
      password,
      role,
    }).then((registerResponse: Cypress.Response<DebugCodeResponse>) => {
      expect(registerResponse.status).to.eq(200);
      expect(registerResponse.body.debugCode).to.match(/^\d{6}$/);

      cy.request('POST', `${apiUrl()}/auth/verify-email`, {
        email,
        code: registerResponse.body.debugCode,
      }).its('status').should('eq', 200);

      cy.request('POST', `${apiUrl()}/auth/login`, {
        email,
        password,
      }).its('status').should('eq', 200);
    });
  };

  it('runs health, auth, vacancies and applications flow', () => {
    cy.request('GET', healthUrl()).its('status').should('eq', 200);

    cy.request('POST', `${apiUrl()}/auth/register`, {
      email: pendingEmail,
      password,
      role: 'candidate',
    }).then((registerPending: Cypress.Response<DebugCodeResponse>) => {
      expect(registerPending.status).to.eq(200);
      expect(registerPending.body.debugCode).to.match(/^\d{6}$/);

      cy.request('POST', `${apiUrl()}/auth/resend-verification`, {
        email: pendingEmail,
      }).then((resendResponse: Cypress.Response<DebugCodeResponse>) => {
        expect(resendResponse.status).to.eq(200);
        expect(resendResponse.body.debugCode).to.match(/^\d{6}$/);

        cy.request('POST', `${apiUrl()}/auth/verify-email`, {
          email: pendingEmail,
          code: resendResponse.body.debugCode,
        }).its('status').should('eq', 200);
      });
    });

    cy.request('POST', `${apiUrl()}/auth/register`, {
      email: recoveryEmail,
      password,
      role: 'candidate',
    }).then((registerRecovery: Cypress.Response<DebugCodeResponse>) => {
      expect(registerRecovery.status).to.eq(200);

      cy.request('POST', `${apiUrl()}/auth/verify-email`, {
        email: recoveryEmail,
        code: registerRecovery.body.debugCode,
      }).its('status').should('eq', 200);

      cy.request('POST', `${apiUrl()}/auth/forgot-password`, {
        email: recoveryEmail,
      }).then((forgotResponse: Cypress.Response<DebugCodeResponse>) => {
        expect(forgotResponse.status).to.eq(200);
        expect(forgotResponse.body.debugCode).to.match(/^\d{6}$/);

        cy.request('POST', `${apiUrl()}/auth/reset-password`, {
          email: recoveryEmail,
          code: forgotResponse.body.debugCode,
          newPassword: 'NovaSenha1',
        }).its('status').should('eq', 200);
      });
    });

    registerVerifyAndLogin(recruiterEmail, 'recruiter');

    cy.request('GET', `${apiUrl()}/auth/me`).then((meResponse: Cypress.Response<AuthenticatedUserResponse>) => {
      expect(meResponse.status).to.eq(200);
      expect(meResponse.body.user.email).to.eq(recruiterEmail);
    });

    cy.request('PUT', `${apiUrl()}/users/me/profile`, {
      fullName: 'Recruiter Cypress',
      location: 'São Paulo',
      experienceYears: 7,
      headline: 'Talent Acquisition',
    }).then((updateProfileResponse: Cypress.Response<UserProfileResponse>) => {
      expect(updateProfileResponse.status).to.eq(200);
      expect(updateProfileResponse.body.profile.fullName).to.eq('Recruiter Cypress');
    });

    cy.request('GET', `${apiUrl()}/users/me/profile`).then((profileResponse: Cypress.Response<UserProfileResponse>) => {
      expect(profileResponse.status).to.eq(200);
      expect(profileResponse.body.profile.email).to.eq(recruiterEmail);
    });

    cy.request('GET', `${apiUrl()}/users/me/dashboard`).then((dashboardResponse: Cypress.Response<DashboardResponse>) => {
      expect(dashboardResponse.status).to.eq(200);
      expect(dashboardResponse.body.kpis).to.not.equal(undefined);
    });

    cy.request('POST', `${apiUrl()}/vacancies`, {
      title: `QA Cypress ${unique}`,
      description: 'Vaga para validar testes de API',
      location: 'Remoto',
      workModel: 'híbrido',
    }).then((createVacancyResponse: Cypress.Response<VacancyResponse>) => {
      expect(createVacancyResponse.status).to.eq(201);
      const vacancyId = createVacancyResponse.body.vacancy.id as number;

      cy.request('GET', `${apiUrl()}/vacancies`).then((listVacanciesResponse: Cypress.Response<VacancyListResponse>) => {
        expect(listVacanciesResponse.status).to.eq(200);
        expect(listVacanciesResponse.body.vacancies).to.have.length.greaterThan(0);
      });

      cy.request('GET', `${apiUrl()}/vacancies/${vacancyId}`).then((vacancyByIDResponse: Cypress.Response<VacancyResponse>) => {
        expect(vacancyByIDResponse.status).to.eq(200);
        expect(vacancyByIDResponse.body.vacancy.id).to.eq(vacancyId);
      });

      cy.request('PATCH', `${apiUrl()}/vacancies/${vacancyId}/status`, {
        status: 'concluida',
      }).then((statusResponse: Cypress.Response<VacancyResponse>) => {
        expect(statusResponse.status).to.eq(200);
        expect(statusResponse.body.vacancy.status).to.eq('concluida');
      });

      cy.request('PATCH', `${apiUrl()}/vacancies/${vacancyId}/status`, {
        status: 'aberta',
      }).its('status').should('eq', 200);

      cy.request('GET', `${apiUrl()}/users/me/vacancies`).then((myVacanciesResponse: Cypress.Response<VacancyListResponse>) => {
        expect(myVacanciesResponse.status).to.eq(200);
        expect(myVacanciesResponse.body.vacancies).to.have.length.greaterThan(0);
      });

      cy.request('POST', `${apiUrl()}/auth/logout`).its('status').should('eq', 200);

      registerVerifyAndLogin(candidateEmail, 'candidate');

      cy.request({
        method: 'POST',
        url: `${apiUrl()}/vacancies/999999/apply`,
        body: {},
        failOnStatusCode: false,
      }).then((notFoundApply: Cypress.Response<unknown>) => {
        expect(notFoundApply.status).to.eq(404);
      });

      cy.request('POST', `${apiUrl()}/vacancies/${vacancyId}/apply`, {}).then((applyResponse: Cypress.Response<ApplicationResponse>) => {
        expect(applyResponse.status).to.eq(201);
        const applicationId = applyResponse.body.application.id as number;

        cy.request('GET', `${apiUrl()}/users/me/applications?page=1&pageSize=5`).then((mine: Cypress.Response<ApplicationListResponse>) => {
          expect(mine.status).to.eq(200);
          expect(mine.body.applications).to.have.length.greaterThan(0);
          expect(mine.body.pagination.page).to.eq(1);
        });

        cy.request('POST', `${apiUrl()}/auth/logout`).its('status').should('eq', 200);

        cy.request('POST', `${apiUrl()}/auth/login`, {
          email: recruiterEmail,
          password,
        }).its('status').should('eq', 200);

        cy.request('GET', `${apiUrl()}/users/me/vacancies/${vacancyId}/applications?page=1&pageSize=10`).then((listByVacancy: Cypress.Response<ApplicationListResponse>) => {
          expect(listByVacancy.status).to.eq(200);
          expect(listByVacancy.body.applications).to.have.length.greaterThan(0);
        });

        cy.request('PATCH', `${apiUrl()}/applications/${applicationId}/status`, {
          status: 'entrevista',
        }).then((statusUpdate: Cypress.Response<ApplicationResponse>) => {
          expect(statusUpdate.status).to.eq(200);
          expect(statusUpdate.body.application.status).to.eq('entrevista');
        });

        cy.request('DELETE', `${apiUrl()}/vacancies/${vacancyId}`).then((deleteVacancyResponse: Cypress.Response<unknown>) => {
          expect(deleteVacancyResponse.status).to.eq(200);
        });
      });
    });
  });
});
