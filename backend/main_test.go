package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"recrutamento-backend/internal/config"
	"recrutamento-backend/internal/database"

	"github.com/glebarez/sqlite"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type authResponse struct {
	User struct {
		ID    uint   `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

type registerAPIResponse struct {
	Message   string `json:"message"`
	Email     string `json:"email"`
	DebugCode string `json:"debugCode"`
}

type vacancyEnvelope struct {
	Vacancy struct {
		ID uint `json:"id"`
	} `json:"vacancy"`
}

type applicationsEnvelope struct {
	Applications []struct {
		ID        uint   `json:"id"`
		Status    string `json:"status"`
		Candidate struct {
			Email string `json:"email"`
		} `json:"candidate"`
	} `json:"applications"`
	Pagination struct {
		Page       int   `json:"page"`
		PageSize   int   `json:"pageSize"`
		Total      int64 `json:"total"`
		TotalPages int   `json:"totalPages"`
	} `json:"pagination"`
}

type vacanciesEnvelope struct {
	Vacancies []struct {
		ID uint `json:"id"`
	} `json:"vacancies"`
	Pagination struct {
		Page       int   `json:"page"`
		PageSize   int   `json:"pageSize"`
		Total      int64 `json:"total"`
		TotalPages int   `json:"totalPages"`
	} `json:"pagination"`
}

func TestAuthUsesHttpOnlyCookie(t *testing.T) {
	router, env := newTestRouter(t)

	registerResponse := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    "cookie@example.com",
		"password": "Senha123",
		"role":     "candidate",
	}, nil)

	if registerResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", registerResponse.Code)
	}

	var registerPayload registerAPIResponse
	decodeResponse(t, registerResponse, &registerPayload)
	if registerPayload.DebugCode == "" {
		t.Fatal("expected debug code in register response")
	}

	verifyResponse := performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": "cookie@example.com",
		"code":  registerPayload.DebugCode,
	}, nil)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/verify-email, got %d", verifyResponse.Code)
	}

	loginResponse := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "cookie@example.com",
		"password": "Senha123",
	}, nil)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/login, got %d", loginResponse.Code)
	}

	authCookie := findCookie(t, loginResponse, env.CookieName)
	if !authCookie.HttpOnly {
		t.Fatal("expected auth cookie to be HttpOnly")
	}

	meResponse := performJSONRequest(router, http.MethodGet, "/api/auth/me", nil, []*http.Cookie{authCookie})
	if meResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/me, got %d", meResponse.Code)
	}

	var mePayload authResponse
	decodeResponse(t, meResponse, &mePayload)
	if mePayload.User.Email != "cookie@example.com" {
		t.Fatalf("expected authenticated user email, got %s", mePayload.User.Email)
	}

	logoutResponse := performJSONRequest(router, http.MethodPost, "/api/auth/logout", nil, []*http.Cookie{authCookie})
	if logoutResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/logout, got %d", logoutResponse.Code)
	}

	clearedCookie := findCookie(t, logoutResponse, env.CookieName)
	if clearedCookie.MaxAge >= 0 {
		t.Fatal("expected logout to clear the auth cookie")
	}
}

func TestForgotAndResetPasswordFlow(t *testing.T) {
	router, _ := newTestRouter(t)

	registerResponse := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    "reset@example.com",
		"password": "Senha123",
		"role":     "candidate",
	}, nil)
	if registerResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/register, got %d", registerResponse.Code)
	}

	var registerPayload registerAPIResponse
	decodeResponse(t, registerResponse, &registerPayload)

	verifyResponse := performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": "reset@example.com",
		"code":  registerPayload.DebugCode,
	}, nil)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/verify-email, got %d", verifyResponse.Code)
	}

	forgotResponse := performJSONRequest(router, http.MethodPost, "/api/auth/forgot-password", map[string]string{
		"email": "reset@example.com",
	}, nil)
	if forgotResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/forgot-password, got %d", forgotResponse.Code)
	}

	var forgotPayload registerAPIResponse
	decodeResponse(t, forgotResponse, &forgotPayload)
	if forgotPayload.DebugCode == "" {
		t.Fatal("expected debug code in forgot-password response")
	}

	resetResponse := performJSONRequest(router, http.MethodPost, "/api/auth/reset-password", map[string]string{
		"email":       "reset@example.com",
		"code":        forgotPayload.DebugCode,
		"newPassword": "Nick@1234",
	}, nil)
	if resetResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from /auth/reset-password, got %d", resetResponse.Code)
	}

	oldLogin := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "reset@example.com",
		"password": "Senha123",
	}, nil)
	if oldLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 with old password, got %d", oldLogin.Code)
	}

	newLogin := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "reset@example.com",
		"password": "Nick@1234",
	}, nil)
	if newLogin.Code != http.StatusOK {
		t.Fatalf("expected status 200 with new password, got %d", newLogin.Code)
	}
}

func TestVacancyPaginationAndApplicationStages(t *testing.T) {
	router, env := newTestRouter(t)

	recruiterCookie := registerAndGetCookie(t, router, env.CookieName, "recruiter@example.com", "recruiter")

	var firstVacancyID uint
	for index := 1; index <= 11; index++ {
		response := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
			"title":       fmt.Sprintf("Vaga %d", index),
			"description": "Processo seletivo estruturado",
			"location":    "São Paulo",
			"workModel":   "Híbrido",
		}, []*http.Cookie{recruiterCookie})

		if response.Code != http.StatusCreated {
			t.Fatalf("expected status 201 when creating vacancy, got %d", response.Code)
		}

		if index == 1 {
			var payload vacancyEnvelope
			decodeResponse(t, response, &payload)
			firstVacancyID = payload.Vacancy.ID
		}
	}

	vacanciesResponse := performJSONRequest(router, http.MethodGet, "/api/vacancies?page=2&pageSize=5", nil, nil)
	if vacanciesResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 when listing vacancies, got %d", vacanciesResponse.Code)
	}

	var vacanciesPayload vacanciesEnvelope
	decodeResponse(t, vacanciesResponse, &vacanciesPayload)
	if len(vacanciesPayload.Vacancies) != 5 {
		t.Fatalf("expected 5 vacancies on page 2, got %d", len(vacanciesPayload.Vacancies))
	}
	if vacanciesPayload.Pagination.Total != 11 || vacanciesPayload.Pagination.TotalPages != 3 {
		t.Fatalf("unexpected pagination metadata: %+v", vacanciesPayload.Pagination)
	}

	candidateCookie := registerAndGetCookie(t, router, env.CookieName, "candidate@example.com", "candidate")

	applyResponse := performJSONRequest(router, http.MethodPost, fmt.Sprintf("/api/vacancies/%d/apply", firstVacancyID), nil, []*http.Cookie{candidateCookie})
	if applyResponse.Code != http.StatusCreated {
		t.Fatalf("expected status 201 when applying to vacancy, got %d", applyResponse.Code)
	}

	var applyPayload applicationsEnvelope
	decodeResponse(t, applyResponse, &applyPayload)

	ownerApplicationsResponse := performJSONRequest(router, http.MethodGet, fmt.Sprintf("/api/users/me/vacancies/%d/applications?page=1&pageSize=10", firstVacancyID), nil, []*http.Cookie{recruiterCookie})
	if ownerApplicationsResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 when listing vacancy applications, got %d", ownerApplicationsResponse.Code)
	}

	var ownerApplicationsPayload applicationsEnvelope
	decodeResponse(t, ownerApplicationsResponse, &ownerApplicationsPayload)
	if len(ownerApplicationsPayload.Applications) != 1 {
		t.Fatalf("expected 1 application for vacancy, got %d", len(ownerApplicationsPayload.Applications))
	}
	if ownerApplicationsPayload.Applications[0].Candidate.Email != "candidate@example.com" {
		t.Fatalf("unexpected candidate email: %s", ownerApplicationsPayload.Applications[0].Candidate.Email)
	}

	updateResponse := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/applications/%d/status", ownerApplicationsPayload.Applications[0].ID), map[string]string{
		"status": "entrevista",
	}, []*http.Cookie{recruiterCookie})
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 when updating application status, got %d", updateResponse.Code)
	}

	myApplicationsResponse := performJSONRequest(router, http.MethodGet, "/api/users/me/applications?page=1&pageSize=10", nil, []*http.Cookie{candidateCookie})
	if myApplicationsResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 when listing candidate applications, got %d", myApplicationsResponse.Code)
	}

	var myApplicationsPayload applicationsEnvelope
	decodeResponse(t, myApplicationsResponse, &myApplicationsPayload)
	if myApplicationsPayload.Applications[0].Status != "entrevista" {
		t.Fatalf("expected updated stage 'entrevista', got %s", myApplicationsPayload.Applications[0].Status)
	}
}

func newTestRouter(t *testing.T) (*gin.Engine, config.Env) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite database: %v", err)
	}

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	env := config.Env{
		JWTSecret:    "test-secret",
		CORSOrigin:   "http://localhost:5173",
		CookieName:   "test_auth_cookie",
		CookieSecure: false,
		EmailVerificationDebug: true,
	}

	return setupRouter(env, db), env
}

func registerAndGetCookie(t *testing.T, router *gin.Engine, cookieName string, email string, role string) *http.Cookie {
	t.Helper()
	response := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    email,
		"password": "Senha123",
		"role":     role,
	}, nil)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200 when registering user, got %d", response.Code)
	}

	var payload registerAPIResponse
	decodeResponse(t, response, &payload)
	if payload.DebugCode == "" {
		t.Fatal("expected debug code in register response")
	}

	verifyResponse := performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": email,
		"code":  payload.DebugCode,
	}, nil)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 when verifying email, got %d", verifyResponse.Code)
	}

	loginResponse := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    email,
		"password": "Senha123",
	}, nil)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 when logging in, got %d", loginResponse.Code)
	}

	var loginPayload authResponse
	decodeResponse(t, loginResponse, &loginPayload)
	if loginPayload.User.Role != role {
		t.Fatalf("expected logged role %s, got %s", role, loginPayload.User.Role)
	}

	return findCookie(t, loginResponse, cookieName)
}

func performJSONRequest(router *gin.Engine, method, path string, body any, cookies []*http.Cookie) *httptest.ResponseRecorder {
	var requestBody *bytes.Reader
	if body == nil {
		requestBody = bytes.NewReader(nil)
	} else {
		payload, _ := json.Marshal(body)
		requestBody = bytes.NewReader(payload)
	}

	request := httptest.NewRequest(method, path, requestBody)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func findCookie(t *testing.T, response *httptest.ResponseRecorder, cookieName string) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == cookieName {
			return cookie
		}
	}

	t.Fatalf("cookie %s not found in response", cookieName)
	return nil
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
}

func TestResendVerificationHappyPathAndNotFound(t *testing.T) {
	router, _ := newTestRouter(t)

	registerResponse := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    "resend@example.com",
		"password": "Senha123",
		"role":     "candidate",
	}, nil)
	if registerResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from register, got %d", registerResponse.Code)
	}

	resendResponse := performJSONRequest(router, http.MethodPost, "/api/auth/resend-verification", map[string]string{
		"email": "resend@example.com",
	}, nil)
	if resendResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from resend, got %d", resendResponse.Code)
	}

	var resendPayload registerAPIResponse
	decodeResponse(t, resendResponse, &resendPayload)
	if resendPayload.DebugCode == "" {
		t.Fatal("expected debug code in resend response")
	}

	verifyResponse := performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": "resend@example.com",
		"code":  resendPayload.DebugCode,
	}, nil)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200 from verify, got %d", verifyResponse.Code)
	}

	notFoundResend := performJSONRequest(router, http.MethodPost, "/api/auth/resend-verification", map[string]string{
		"email": "missing@example.com",
	}, nil)
	if notFoundResend.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 for missing user on resend, got %d", notFoundResend.Code)
	}
}

func TestVacancyAndApplicationErrorBranches(t *testing.T) {
	router, env := newTestRouter(t)

	recruiterOne := registerAndGetCookie(t, router, env.CookieName, "rec.one@example.com", "recruiter")
	recruiterTwo := registerAndGetCookie(t, router, env.CookieName, "rec.two@example.com", "recruiter")
	candidate := registerAndGetCookie(t, router, env.CookieName, "cand.one@example.com", "candidate")

	createByCandidate := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
		"title":       "Nao Pode",
		"description": "x",
		"location":    "x",
		"workModel":   "remoto",
	}, []*http.Cookie{candidate})
	if createByCandidate.Code != http.StatusForbidden {
		t.Fatalf("expected 403 candidate creating vacancy, got %d", createByCandidate.Code)
	}

	badPayload := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
		"title": "Sem campos obrigatorios",
	}, []*http.Cookie{recruiterOne})
	if badPayload.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid vacancy payload, got %d", badPayload.Code)
	}

	created := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
		"title":       "Vaga Branch",
		"description": "Descricao",
		"location":    "SP",
		"workModel":   "remoto",
	}, []*http.Cookie{recruiterOne})
	if created.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating vacancy, got %d", created.Code)
	}
	var vacancyPayload vacancyEnvelope
	decodeResponse(t, created, &vacancyPayload)
	vacancyID := vacancyPayload.Vacancy.ID

	notFoundGet := performJSONRequest(router, http.MethodGet, "/api/vacancies/999999", nil, nil)
	if notFoundGet.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing vacancy, got %d", notFoundGet.Code)
	}

	listMineCandidate := performJSONRequest(router, http.MethodGet, "/api/users/me/vacancies", nil, []*http.Cookie{candidate})
	if listMineCandidate.Code != http.StatusForbidden {
		t.Fatalf("expected 403 candidate listing own vacancies, got %d", listMineCandidate.Code)
	}

	updateByAnotherRecruiter := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/vacancies/%d/status", vacancyID), map[string]string{
		"status": "concluida",
	}, []*http.Cookie{recruiterTwo})
	if updateByAnotherRecruiter.Code != http.StatusForbidden {
		t.Fatalf("expected 403 updating vacancy owned by another recruiter, got %d", updateByAnotherRecruiter.Code)
	}

	updateMissing := performJSONRequest(router, http.MethodPatch, "/api/vacancies/999999/status", map[string]string{
		"status": "concluida",
	}, []*http.Cookie{recruiterOne})
	if updateMissing.Code != http.StatusNotFound {
		t.Fatalf("expected 404 updating missing vacancy, got %d", updateMissing.Code)
	}

	deleteByAnotherRecruiter := performJSONRequest(router, http.MethodDelete, fmt.Sprintf("/api/vacancies/%d", vacancyID), nil, []*http.Cookie{recruiterTwo})
	if deleteByAnotherRecruiter.Code != http.StatusForbidden {
		t.Fatalf("expected 403 deleting vacancy owned by another recruiter, got %d", deleteByAnotherRecruiter.Code)
	}

	applyMissing := performJSONRequest(router, http.MethodPost, "/api/vacancies/999999/apply", nil, []*http.Cookie{candidate})
	if applyMissing.Code != http.StatusNotFound {
		t.Fatalf("expected 404 applying to missing vacancy, got %d", applyMissing.Code)
	}

	firstApply := performJSONRequest(router, http.MethodPost, fmt.Sprintf("/api/vacancies/%d/apply", vacancyID), nil, []*http.Cookie{candidate})
	if firstApply.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying to existing vacancy, got %d", firstApply.Code)
	}

	duplicateApply := performJSONRequest(router, http.MethodPost, fmt.Sprintf("/api/vacancies/%d/apply", vacancyID), nil, []*http.Cookie{candidate})
	if duplicateApply.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate apply, got %d", duplicateApply.Code)
	}

	applicationsByAnotherRecruiter := performJSONRequest(router, http.MethodGet, fmt.Sprintf("/api/users/me/vacancies/%d/applications", vacancyID), nil, []*http.Cookie{recruiterTwo})
	if applicationsByAnotherRecruiter.Code != http.StatusForbidden {
		t.Fatalf("expected 403 listing applications of vacancy not owned, got %d", applicationsByAnotherRecruiter.Code)
	}

	missingVacancyApplications := performJSONRequest(router, http.MethodGet, "/api/users/me/vacancies/999999/applications", nil, []*http.Cookie{recruiterOne})
	if missingVacancyApplications.Code != http.StatusNotFound {
		t.Fatalf("expected 404 listing applications for missing vacancy, got %d", missingVacancyApplications.Code)
	}
}

func TestApplicationUpdateStatusBranches(t *testing.T) {
	router, env := newTestRouter(t)

	recruiterOne := registerAndGetCookie(t, router, env.CookieName, "status.rec1@example.com", "recruiter")
	recruiterTwo := registerAndGetCookie(t, router, env.CookieName, "status.rec2@example.com", "recruiter")
	candidate := registerAndGetCookie(t, router, env.CookieName, "status.cand@example.com", "candidate")

	createVacancy := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
		"title":       "Vaga Status",
		"description": "Fluxo de status",
		"location":    "SP",
		"workModel":   "remoto",
	}, []*http.Cookie{recruiterOne})
	if createVacancy.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating vacancy, got %d", createVacancy.Code)
	}

	var vacancyPayload vacancyEnvelope
	decodeResponse(t, createVacancy, &vacancyPayload)
	vacancyID := vacancyPayload.Vacancy.ID

	apply := performJSONRequest(router, http.MethodPost, fmt.Sprintf("/api/vacancies/%d/apply", vacancyID), nil, []*http.Cookie{candidate})
	if apply.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying to vacancy, got %d", apply.Code)
	}

	applications := performJSONRequest(router, http.MethodGet, fmt.Sprintf("/api/users/me/vacancies/%d/applications", vacancyID), nil, []*http.Cookie{recruiterOne})
	if applications.Code != http.StatusOK {
		t.Fatalf("expected 200 listing applications, got %d", applications.Code)
	}

	var appsPayload applicationsEnvelope
	decodeResponse(t, applications, &appsPayload)
	if len(appsPayload.Applications) == 0 {
		t.Fatal("expected at least one application")
	}
	applicationID := appsPayload.Applications[0].ID

	forbiddenByCandidate := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/applications/%d/status", applicationID), map[string]string{
		"status": "triagem",
	}, []*http.Cookie{candidate})
	if forbiddenByCandidate.Code != http.StatusForbidden {
		t.Fatalf("expected 403 candidate updating status, got %d", forbiddenByCandidate.Code)
	}

	badPayload := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/applications/%d/status", applicationID), map[string]string{}, []*http.Cookie{recruiterOne})
	if badPayload.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid payload, got %d", badPayload.Code)
	}

	invalidStatus := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/applications/%d/status", applicationID), map[string]string{
		"status": "status-invalido",
	}, []*http.Cookie{recruiterOne})
	if invalidStatus.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid status, got %d", invalidStatus.Code)
	}

	forbiddenByOtherRecruiter := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/applications/%d/status", applicationID), map[string]string{
		"status": "triagem",
	}, []*http.Cookie{recruiterTwo})
	if forbiddenByOtherRecruiter.Code != http.StatusForbidden {
		t.Fatalf("expected 403 other recruiter updating status, got %d", forbiddenByOtherRecruiter.Code)
	}

	notFound := performJSONRequest(router, http.MethodPatch, "/api/applications/999999/status", map[string]string{
		"status": "triagem",
	}, []*http.Cookie{recruiterOne})
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 updating missing application, got %d", notFound.Code)
	}
}