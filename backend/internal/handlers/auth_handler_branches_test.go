package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"recrutamento-backend/internal/config"
	"recrutamento-backend/internal/database"
	"recrutamento-backend/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newAuthTestHandler(t *testing.T) AuthHandler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return NewAuthHandler(db, config.Env{
		JWTSecret:                       "test-secret",
		CookieName:                      "test_cookie",
		EmailVerificationCodeTTLMinutes: 10,
		EmailVerificationDebug:          true,
	})
}

func performAuthRequest(handlerFunc func(*gin.Context), method string, body any) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	handlerFunc(ctx)
	return rec
}

func performAuthRequestWithContextValue(handlerFunc func(*gin.Context), method string, body any, key string, value any) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Set(key, value)
	handlerFunc(ctx)
	return rec
}

func performAuthRawRequest(handlerFunc func(*gin.Context), method string, rawBody string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/", bytes.NewReader([]byte(rawBody)))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	handlerFunc(ctx)
	return rec
}

func TestAuthHandlerRegisterAndVerifyBranches(t *testing.T) {
	h := newAuthTestHandler(t)

	invalidRole := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "user1@example.com",
		"password": "Senha123",
		"role":     "admin",
	})
	if invalidRole.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid role, got %d", invalidRole.Code)
	}

	register := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "user1@example.com",
		"password": "Senha123",
		"role":     "candidate",
	})
	if register.Code != http.StatusOK {
		t.Fatalf("expected 200 register, got %d", register.Code)
	}

	var registerPayload registerResponse
	if err := json.Unmarshal(register.Body.Bytes(), &registerPayload); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}
	if registerPayload.DebugCode == "" {
		t.Fatal("expected debug code in register response")
	}

	duplicate := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "user1@example.com",
		"password": "Senha123",
		"role":     "candidate",
	})
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate register, got %d", duplicate.Code)
	}

	verifyMissingUser := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "missing@example.com",
		"code":  "123456",
	})
	if verifyMissingUser.Code != http.StatusNotFound {
		t.Fatalf("expected 404 missing user verify, got %d", verifyMissingUser.Code)
	}

	verifyWrongCode := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "user1@example.com",
		"code":  "000000",
	})
	if verifyWrongCode.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 wrong verify code, got %d", verifyWrongCode.Code)
	}

	verifyOk := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "user1@example.com",
		"code":  registerPayload.DebugCode,
	})
	if verifyOk.Code != http.StatusOK {
		t.Fatalf("expected 200 verify ok, got %d", verifyOk.Code)
	}

	verifyAlready := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "user1@example.com",
		"code":  registerPayload.DebugCode,
	})
	if verifyAlready.Code != http.StatusOK {
		t.Fatalf("expected 200 verify already, got %d", verifyAlready.Code)
	}
}

func TestAuthHandlerForgotAndResetBranches(t *testing.T) {
	h := newAuthTestHandler(t)

	register := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "user2@example.com",
		"password": "Senha123",
		"role":     "candidate",
	})
	if register.Code != http.StatusOK {
		t.Fatalf("expected 200 register user2, got %d", register.Code)
	}

	var registerPayload registerResponse
	if err := json.Unmarshal(register.Body.Bytes(), &registerPayload); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}

	verify := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "user2@example.com",
		"code":  registerPayload.DebugCode,
	})
	if verify.Code != http.StatusOK {
		t.Fatalf("expected 200 verify user2, got %d", verify.Code)
	}

	forgotInvalidEmail := performAuthRequest(h.ForgotPassword, http.MethodPost, map[string]string{
		"email": "invalido",
	})
	if forgotInvalidEmail.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid email forgot, got %d", forgotInvalidEmail.Code)
	}

	forgotMissing := performAuthRequest(h.ForgotPassword, http.MethodPost, map[string]string{
		"email": "missing@example.com",
	})
	if forgotMissing.Code != http.StatusOK {
		t.Fatalf("expected 200 missing email forgot, got %d", forgotMissing.Code)
	}

	forgot := performAuthRequest(h.ForgotPassword, http.MethodPost, map[string]string{
		"email": "user2@example.com",
	})
	if forgot.Code != http.StatusOK {
		t.Fatalf("expected 200 forgot, got %d", forgot.Code)
	}

	var forgotPayload registerResponse
	if err := json.Unmarshal(forgot.Body.Bytes(), &forgotPayload); err != nil {
		t.Fatalf("failed to decode forgot response: %v", err)
	}
	if forgotPayload.DebugCode == "" {
		t.Fatal("expected debug code in forgot response")
	}

	resetInvalidEmail := performAuthRequest(h.ResetPassword, http.MethodPost, map[string]string{
		"email":       "invalido",
		"code":        forgotPayload.DebugCode,
		"newPassword": "NovaSenha1",
	})
	if resetInvalidEmail.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid reset email, got %d", resetInvalidEmail.Code)
	}

	resetBadPassword := performAuthRequest(h.ResetPassword, http.MethodPost, map[string]string{
		"email":       "user2@example.com",
		"code":        forgotPayload.DebugCode,
		"newPassword": "abcdef",
	})
	if resetBadPassword.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid reset password, got %d", resetBadPassword.Code)
	}

	resetWrongCode := performAuthRequest(h.ResetPassword, http.MethodPost, map[string]string{
		"email":       "user2@example.com",
		"code":        "000000",
		"newPassword": "NovaSenha1",
	})
	if resetWrongCode.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 wrong reset code, got %d", resetWrongCode.Code)
	}

	if err := h.db.Model(&models.User{}).Where("email = ?", "user2@example.com").Updates(map[string]any{
		"password_reset_expires_at": time.Now().Add(-1 * time.Minute),
	}).Error; err != nil {
		t.Fatalf("failed to set expired reset code: %v", err)
	}

	resetExpired := performAuthRequest(h.ResetPassword, http.MethodPost, map[string]string{
		"email":       "user2@example.com",
		"code":        forgotPayload.DebugCode,
		"newPassword": "NovaSenha1",
	})
	if resetExpired.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 expired reset code, got %d", resetExpired.Code)
	}

	forgotAgain := performAuthRequest(h.ForgotPassword, http.MethodPost, map[string]string{
		"email": "user2@example.com",
	})
	if forgotAgain.Code != http.StatusOK {
		t.Fatalf("expected 200 forgot again, got %d", forgotAgain.Code)
	}

	var forgotAgainPayload registerResponse
	if err := json.Unmarshal(forgotAgain.Body.Bytes(), &forgotAgainPayload); err != nil {
		t.Fatalf("failed to decode forgot-again response: %v", err)
	}

	resetSuccess := performAuthRequest(h.ResetPassword, http.MethodPost, map[string]string{
		"email":       "user2@example.com",
		"code":        forgotAgainPayload.DebugCode,
		"newPassword": "NovaSenha1",
	})
	if resetSuccess.Code != http.StatusOK {
		t.Fatalf("expected 200 reset success, got %d", resetSuccess.Code)
	}
}

func TestAuthHandlerLoginResendAndMeBranches(t *testing.T) {
	h := newAuthTestHandler(t)

	register := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "user3@example.com",
		"password": "Senha123",
	})
	if register.Code != http.StatusOK {
		t.Fatalf("expected 200 register user3, got %d", register.Code)
	}

	var registerPayload registerResponse
	if err := json.Unmarshal(register.Body.Bytes(), &registerPayload); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}

	badLoginPayload := performAuthRequest(h.Login, http.MethodPost, map[string]string{
		"email": "user3@example.com",
	})
	if badLoginPayload.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 bad login payload, got %d", badLoginPayload.Code)
	}

	loginBeforeVerify := performAuthRequest(h.Login, http.MethodPost, map[string]string{
		"email":    "user3@example.com",
		"password": "Senha123",
	})
	if loginBeforeVerify.Code != http.StatusForbidden {
		t.Fatalf("expected 403 login before verify, got %d", loginBeforeVerify.Code)
	}

	resendBadPayload := performAuthRequest(h.ResendVerificationCode, http.MethodPost, map[string]string{})
	if resendBadPayload.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 resend with bad payload, got %d", resendBadPayload.Code)
	}

	resend := performAuthRequest(h.ResendVerificationCode, http.MethodPost, map[string]string{
		"email": "user3@example.com",
	})
	if resend.Code != http.StatusOK {
		t.Fatalf("expected 200 resend, got %d", resend.Code)
	}

	var resendPayload registerResponse
	if err := json.Unmarshal(resend.Body.Bytes(), &resendPayload); err != nil {
		t.Fatalf("failed to decode resend response: %v", err)
	}

	verify := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "user3@example.com",
		"code":  resendPayload.DebugCode,
	})
	if verify.Code != http.StatusOK {
		t.Fatalf("expected 200 verify, got %d", verify.Code)
	}

	loginWrongPassword := performAuthRequest(h.Login, http.MethodPost, map[string]string{
		"email":    "user3@example.com",
		"password": "Senha999",
	})
	if loginWrongPassword.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 wrong password, got %d", loginWrongPassword.Code)
	}

	loginOk := performAuthRequest(h.Login, http.MethodPost, map[string]string{
		"email":    "user3@example.com",
		"password": "Senha123",
	})
	if loginOk.Code != http.StatusOK {
		t.Fatalf("expected 200 login ok, got %d", loginOk.Code)
	}

	meNotFound := performAuthRequestWithContextValue(h.Me, http.MethodGet, map[string]string{}, "userID", uint(999999))
	if meNotFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 me user not found, got %d", meNotFound.Code)
	}

	var user models.User
	if err := h.db.Where("email = ?", "user3@example.com").First(&user).Error; err != nil {
		t.Fatalf("failed to load user3: %v", err)
	}
	meOk := performAuthRequestWithContextValue(h.Me, http.MethodGet, map[string]string{}, "userID", user.ID)
	if meOk.Code != http.StatusOK {
		t.Fatalf("expected 200 me user found, got %d", meOk.Code)
	}
}

func TestAuthHandlerVerifyWithoutActiveCodeBranch(t *testing.T) {
	h := newAuthTestHandler(t)

	user := models.User{
		Email:         "nocode@example.com",
		Role:          "candidate",
		EmailVerified: false,
		PasswordHash:  "$2a$10$9TGbQh8fmafof0D2xYngP.r6uA3Lk4uN7flT7E7nWqfjq0E4nQ0Ei",
	}
	if err := h.db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user without verification code: %v", err)
	}

	verify := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "nocode@example.com",
		"code":  "123456",
	})
	if verify.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 verify with no active code, got %d", verify.Code)
	}
}

func TestAuthHandlerRegisterValidationBranches(t *testing.T) {
	h := newAuthTestHandler(t)

	invalidEmail := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "invalido",
		"password": "Senha123",
	})
	if invalidEmail.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid email, got %d", invalidEmail.Code)
	}

	invalidPassword := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "valid@example.com",
		"password": "abcdef",
	})
	if invalidPassword.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid password, got %d", invalidPassword.Code)
	}

	defaultRole := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "default.role@example.com",
		"password": "Senha123",
	})
	if defaultRole.Code != http.StatusOK {
		t.Fatalf("expected 200 register with default role, got %d", defaultRole.Code)
	}
}

func TestAuthHandlerVerifyExpiredCodeBranch(t *testing.T) {
	h := newAuthTestHandler(t)

	register := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "expired.verify@example.com",
		"password": "Senha123",
		"role":     "candidate",
	})
	if register.Code != http.StatusOK {
		t.Fatalf("expected 200 register, got %d", register.Code)
	}

	if err := h.db.Model(&models.User{}).Where("email = ?", "expired.verify@example.com").Updates(map[string]any{
		"email_verification_expires_at": time.Now().Add(-1 * time.Minute),
	}).Error; err != nil {
		t.Fatalf("failed to expire verification code: %v", err)
	}

	verifyExpired := performAuthRequest(h.VerifyEmail, http.MethodPost, map[string]string{
		"email": "expired.verify@example.com",
		"code":  "123456",
	})
	if verifyExpired.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 expired verification code, got %d", verifyExpired.Code)
	}
}

func TestAuthHandlerDatabaseErrorBranches(t *testing.T) {
	h := newAuthTestHandler(t)

	if err := h.db.Migrator().DropTable(&models.User{}); err != nil {
		t.Fatalf("failed to drop users table: %v", err)
	}

	register := performAuthRequest(h.Register, http.MethodPost, map[string]string{
		"email":    "db.error@example.com",
		"password": "Senha123",
		"role":     "candidate",
	})
	if register.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 register db error, got %d", register.Code)
	}

	forgot := performAuthRequest(h.ForgotPassword, http.MethodPost, map[string]string{
		"email": "db.error@example.com",
	})
	if forgot.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 forgot db error, got %d", forgot.Code)
	}

	resend := performAuthRequest(h.ResendVerificationCode, http.MethodPost, map[string]string{
		"email": "db.error@example.com",
	})
	if resend.Code != http.StatusNotFound {
		t.Fatalf("expected 404 resend when user cannot be found, got %d", resend.Code)
	}
}

func TestAuthHandlerBindErrorBranches(t *testing.T) {
	h := newAuthTestHandler(t)

	register := performAuthRawRequest(h.Register, http.MethodPost, `{"email":`)
	if register.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 register bind error, got %d", register.Code)
	}

	verify := performAuthRawRequest(h.VerifyEmail, http.MethodPost, `{"email":`)
	if verify.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 verify bind error, got %d", verify.Code)
	}

	forgot := performAuthRawRequest(h.ForgotPassword, http.MethodPost, `{"email":`)
	if forgot.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 forgot bind error, got %d", forgot.Code)
	}

	reset := performAuthRawRequest(h.ResetPassword, http.MethodPost, `{"email":`)
	if reset.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 reset bind error, got %d", reset.Code)
	}
}
