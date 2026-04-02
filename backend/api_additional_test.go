package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestProfileDashboardAndVacancyLifecycle(t *testing.T) {
	router, env := newTestRouter(t)

	recruiterCookie := registerAndGetCookie(t, router, env.CookieName, "analytics.recruiter@example.com", "recruiter")
	candidateCookie := registerAndGetCookie(t, router, env.CookieName, "analytics.candidate@example.com", "candidate")

	createVacancy := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
		"title":       "Backend API Engineer",
		"description": "Criar APIs",
		"location":    "SP",
		"workModel":   "remoto",
	}, []*http.Cookie{recruiterCookie})
	if createVacancy.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating vacancy, got %d", createVacancy.Code)
	}

	var vacancyPayload vacancyEnvelope
	decodeResponse(t, createVacancy, &vacancyPayload)
	vacancyID := vacancyPayload.Vacancy.ID

	apply := performJSONRequest(router, http.MethodPost, fmt.Sprintf("/api/vacancies/%d/apply", vacancyID), nil, []*http.Cookie{candidateCookie})
	if apply.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying to vacancy, got %d", apply.Code)
	}

	dashboard := performJSONRequest(router, http.MethodGet, "/api/users/me/dashboard", nil, []*http.Cookie{recruiterCookie})
	if dashboard.Code != http.StatusOK {
		t.Fatalf("expected 200 for recruiter dashboard, got %d", dashboard.Code)
	}

	candidateDashboard := performJSONRequest(router, http.MethodGet, "/api/users/me/dashboard", nil, []*http.Cookie{candidateCookie})
	if candidateDashboard.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for candidate dashboard, got %d", candidateDashboard.Code)
	}

	updateProfile := performJSONRequest(router, http.MethodPut, "/api/users/me/profile", map[string]any{
		"fullName":        "Analista Recruiter",
		"experienceYears": 7,
		"location":        "São Paulo",
	}, []*http.Cookie{recruiterCookie})
	if updateProfile.Code != http.StatusOK {
		t.Fatalf("expected 200 updating profile, got %d", updateProfile.Code)
	}

	invalidProfile := performJSONRequest(router, http.MethodPut, "/api/users/me/profile", map[string]any{
		"experienceYears": -1,
	}, []*http.Cookie{recruiterCookie})
	if invalidProfile.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid profile data, got %d", invalidProfile.Code)
	}

	getProfile := performJSONRequest(router, http.MethodGet, "/api/users/me/profile", nil, []*http.Cookie{recruiterCookie})
	if getProfile.Code != http.StatusOK {
		t.Fatalf("expected 200 getting profile, got %d", getProfile.Code)
	}

	updateVacancyStatus := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/vacancies/%d/status", vacancyID), map[string]string{
		"status": "concluida",
	}, []*http.Cookie{recruiterCookie})
	if updateVacancyStatus.Code != http.StatusOK {
		t.Fatalf("expected 200 updating vacancy status, got %d", updateVacancyStatus.Code)
	}

	invalidStatus := performJSONRequest(router, http.MethodPatch, fmt.Sprintf("/api/vacancies/%d/status", vacancyID), map[string]string{
		"status": "invalida",
	}, []*http.Cookie{recruiterCookie})
	if invalidStatus.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", invalidStatus.Code)
	}

	mine := performJSONRequest(router, http.MethodGet, "/api/users/me/vacancies", nil, []*http.Cookie{recruiterCookie})
	if mine.Code != http.StatusOK {
		t.Fatalf("expected 200 listing mine vacancies, got %d", mine.Code)
	}

	getByID := performJSONRequest(router, http.MethodGet, fmt.Sprintf("/api/vacancies/%d", vacancyID), nil, nil)
	if getByID.Code != http.StatusOK {
		t.Fatalf("expected 200 getting vacancy by id, got %d", getByID.Code)
	}

	deleteVacancy := performJSONRequest(router, http.MethodDelete, fmt.Sprintf("/api/vacancies/%d", vacancyID), nil, []*http.Cookie{recruiterCookie})
	if deleteVacancy.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting vacancy, got %d", deleteVacancy.Code)
	}

	deleteNotFound := performJSONRequest(router, http.MethodDelete, fmt.Sprintf("/api/vacancies/%d", vacancyID), nil, []*http.Cookie{recruiterCookie})
	if deleteNotFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 deleting already removed vacancy, got %d", deleteNotFound.Code)
	}
}

func TestAuthValidationBranchesAndRecovery(t *testing.T) {
	router, env := newTestRouter(t)

	badRegister := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    "invalido",
		"password": "123",
		"role":     "admin",
	}, nil)
	if badRegister.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 bad register, got %d", badRegister.Code)
	}

	register := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    "branch@example.com",
		"password": "Senha123",
		"role":     "candidate",
	}, nil)
	if register.Code != http.StatusOK {
		t.Fatalf("expected 200 register, got %d", register.Code)
	}
	var registerPayload registerAPIResponse
	decodeResponse(t, register, &registerPayload)

	loginBeforeVerify := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "branch@example.com",
		"password": "Senha123",
	}, nil)
	if loginBeforeVerify.Code != http.StatusForbidden {
		t.Fatalf("expected 403 login before verify, got %d", loginBeforeVerify.Code)
	}

	wrongCode := performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": "branch@example.com",
		"code":  "000000",
	}, nil)
	if wrongCode.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 wrong code, got %d", wrongCode.Code)
	}

	verify := performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": "branch@example.com",
		"code":  registerPayload.DebugCode,
	}, nil)
	if verify.Code != http.StatusOK {
		t.Fatalf("expected 200 verify, got %d", verify.Code)
	}

	resendVerified := performJSONRequest(router, http.MethodPost, "/api/auth/resend-verification", map[string]string{
		"email": "branch@example.com",
	}, nil)
	if resendVerified.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 resend for verified email, got %d", resendVerified.Code)
	}

	forgotUnknown := performJSONRequest(router, http.MethodPost, "/api/auth/forgot-password", map[string]string{
		"email": "unknown@example.com",
	}, nil)
	if forgotUnknown.Code != http.StatusOK {
		t.Fatalf("expected 200 forgot unknown email, got %d", forgotUnknown.Code)
	}

	resetWithoutFlow := performJSONRequest(router, http.MethodPost, "/api/auth/reset-password", map[string]string{
		"email":       "branch@example.com",
		"code":        "123456",
		"newPassword": "NovaSenha1",
	}, nil)
	if resetWithoutFlow.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 reset without active flow, got %d", resetWithoutFlow.Code)
	}

	forgot := performJSONRequest(router, http.MethodPost, "/api/auth/forgot-password", map[string]string{
		"email": "branch@example.com",
	}, nil)
	if forgot.Code != http.StatusOK {
		t.Fatalf("expected 200 forgot, got %d", forgot.Code)
	}

	var forgotPayload registerAPIResponse
	decodeResponse(t, forgot, &forgotPayload)

	resetBadPassword := performJSONRequest(router, http.MethodPost, "/api/auth/reset-password", map[string]string{
		"email":       "branch@example.com",
		"code":        forgotPayload.DebugCode,
		"newPassword": "abcdef",
	}, nil)
	if resetBadPassword.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid new password, got %d", resetBadPassword.Code)
	}

	reset := performJSONRequest(router, http.MethodPost, "/api/auth/reset-password", map[string]string{
		"email":       "branch@example.com",
		"code":        forgotPayload.DebugCode,
		"newPassword": "NovaSenha1",
	}, nil)
	if reset.Code != http.StatusOK {
		t.Fatalf("expected 200 reset, got %d", reset.Code)
	}

	loginNew := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "branch@example.com",
		"password": "NovaSenha1",
	}, nil)
	if loginNew.Code != http.StatusOK {
		t.Fatalf("expected 200 login with new password, got %d", loginNew.Code)
	}

	authCookie := findCookie(t, loginNew, env.CookieName)
	if authCookie == nil {
		t.Fatal("expected auth cookie")
	}
}

func TestAuthMiddlewareErrorBranches(t *testing.T) {
	router, env := newTestRouter(t)

	noToken := performJSONRequest(router, http.MethodGet, "/api/auth/me", nil, nil)
	if noToken.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", noToken.Code)
	}

	badFormat := performJSONRequestWithHeaders(router, http.MethodGet, "/api/auth/me", nil, nil, map[string]string{
		"Authorization": "BadToken",
	})
	if badFormat.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with bad authorization header, got %d", badFormat.Code)
	}

	invalidToken := performJSONRequestWithHeaders(router, http.MethodGet, "/api/auth/me", nil, nil, map[string]string{
		"Authorization": "Bearer invalid.token.value",
	})
	if invalidToken.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with invalid token, got %d", invalidToken.Code)
	}

	register := performJSONRequest(router, http.MethodPost, "/api/auth/register", map[string]string{
		"email":    "authbranch@example.com",
		"password": "Senha123",
		"role":     "candidate",
	}, nil)
	var registerPayload registerAPIResponse
	decodeResponse(t, register, &registerPayload)
	_ = performJSONRequest(router, http.MethodPost, "/api/auth/verify-email", map[string]string{
		"email": "authbranch@example.com",
		"code":  registerPayload.DebugCode,
	}, nil)

	login := performJSONRequest(router, http.MethodPost, "/api/auth/login", map[string]string{
		"email":    "authbranch@example.com",
		"password": "Senha123",
	}, nil)
	cookie := findCookie(t, login, env.CookieName)

	me := performJSONRequest(router, http.MethodGet, "/api/auth/me", nil, []*http.Cookie{cookie})
	if me.Code != http.StatusOK {
		t.Fatalf("expected 200 me with valid cookie, got %d", me.Code)
	}
}

func TestVacancyListQueryAndApplicationListForbidden(t *testing.T) {
	router, env := newTestRouter(t)

	recruiterCookie := registerAndGetCookie(t, router, env.CookieName, "query.recruiter@example.com", "recruiter")
	candidateCookie := registerAndGetCookie(t, router, env.CookieName, "query.candidate@example.com", "candidate")

	create := performJSONRequest(router, http.MethodPost, "/api/vacancies", map[string]string{
		"title":       "Engenheiro Backend Golang",
		"description": "API e microsservicos",
		"location":    "Campinas",
		"workModel":   "remoto",
	}, []*http.Cookie{recruiterCookie})
	if create.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating vacancy, got %d", create.Code)
	}

	listWithQuery := performJSONRequest(router, http.MethodGet, "/api/vacancies?q=golang&page=1&pageSize=5", nil, nil)
	if listWithQuery.Code != http.StatusOK {
		t.Fatalf("expected 200 listing vacancies with query, got %d", listWithQuery.Code)
	}

	listMineCandidate := performJSONRequest(router, http.MethodGet, "/api/users/me/applications?page=1&pageSize=5", nil, []*http.Cookie{recruiterCookie})
	if listMineCandidate.Code != http.StatusForbidden {
		t.Fatalf("expected 403 recruiter accessing candidate applications list, got %d", listMineCandidate.Code)
	}

	listMineCandidateOk := performJSONRequest(router, http.MethodGet, "/api/users/me/applications?page=1&pageSize=5", nil, []*http.Cookie{candidateCookie})
	if listMineCandidateOk.Code != http.StatusOK {
		t.Fatalf("expected 200 candidate applications list, got %d", listMineCandidateOk.Code)
	}
}

func performJSONRequestWithHeaders(router *gin.Engine, method, path string, body any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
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

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}
