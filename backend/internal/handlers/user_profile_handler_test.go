package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"recrutamento-backend/internal/database"
	"recrutamento-backend/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newUserProfileTestHandler(t *testing.T) UserProfileHandler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return NewUserProfileHandler(db)
}

func performUserProfileRequest(handlerFunc func(*gin.Context), method string, body any, userID uint) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Set("userID", userID)
	handlerFunc(ctx)
	return rec
}

func TestUserProfileGetMineBranches(t *testing.T) {
	h := newUserProfileTestHandler(t)

	notFound := performUserProfileRequest(h.GetMine, http.MethodGet, map[string]string{}, 999)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing profile, got %d", notFound.Code)
	}

	user := models.User{Email: "profile.get@example.com", Role: "candidate", PasswordHash: "hash", EmailVerified: true}
	if err := h.db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	found := performUserProfileRequest(h.GetMine, http.MethodGet, map[string]string{}, user.ID)
	if found.Code != http.StatusOK {
		t.Fatalf("expected 200 for existing profile, got %d", found.Code)
	}
}

func TestUserProfileUpdateMineBranches(t *testing.T) {
	h := newUserProfileTestHandler(t)

	user := models.User{Email: "profile.update@example.com", Role: "candidate", PasswordHash: "hash", EmailVerified: true}
	if err := h.db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	invalidYears := performUserProfileRequest(h.UpdateMine, http.MethodPut, map[string]any{
		"experienceYears": -1,
	}, user.ID)
	if invalidYears.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid years, got %d", invalidYears.Code)
	}

	updateOk := performUserProfileRequest(h.UpdateMine, http.MethodPut, map[string]any{
		"fullName":        "  Nome Atualizado  ",
		"location":        "  SP  ",
		"experienceYears": 5,
	}, user.ID)
	if updateOk.Code != http.StatusOK {
		t.Fatalf("expected 200 update profile, got %d", updateOk.Code)
	}

	missingUser := performUserProfileRequest(h.UpdateMine, http.MethodPut, map[string]any{
		"fullName":        "Qualquer",
		"experienceYears": 2,
	}, 999999)
	if missingUser.Code != http.StatusNotFound {
		t.Fatalf("expected 404 updating missing user, got %d", missingUser.Code)
	}
}
