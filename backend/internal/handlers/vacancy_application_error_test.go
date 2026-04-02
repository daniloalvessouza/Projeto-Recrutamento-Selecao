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

func newHandlersTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return db
}

func performHandlerRequest(handlerFunc func(*gin.Context), method, target string, body any, userID uint, params gin.Params) *httptest.ResponseRecorder {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}

	req := httptest.NewRequest(method, target, bytes.NewReader(payload))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Params = params
	if userID > 0 {
		ctx.Set("userID", userID)
	}

	handlerFunc(ctx)
	return rec
}

func TestVacancyHandlerListAndDeleteErrorBranches(t *testing.T) {
	db := newHandlersTestDB(t)
	h := NewVacancyHandler(db)

	recruiter := models.User{Email: "vac.err.recruiter@example.com", Role: "recruiter", PasswordHash: "hash", EmailVerified: true}
	candidate := models.User{Email: "vac.err.candidate@example.com", Role: "candidate", PasswordHash: "hash", EmailVerified: true}
	if err := db.Create(&recruiter).Error; err != nil {
		t.Fatalf("failed to create recruiter: %v", err)
	}
	if err := db.Create(&candidate).Error; err != nil {
		t.Fatalf("failed to create candidate: %v", err)
	}

	if err := db.Migrator().DropTable(&models.Vacancy{}); err != nil {
		t.Fatalf("failed to drop vacancy table: %v", err)
	}
	listError := performHandlerRequest(h.List, http.MethodGet, "/vacancies", nil, 0, nil)
	if listError.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 list error branch, got %d", listError.Code)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Vacancy{}, &models.Application{}); err != nil {
		t.Fatalf("failed to recreate tables: %v", err)
	}

	vacancy := models.Vacancy{
		Title:       "Backend Engineer",
		Description: "Descricao",
		Location:    "SP",
		WorkModel:   "remoto",
		Status:      "aberta",
		CreatedByID: recruiter.ID,
	}
	if err := db.Create(&vacancy).Error; err != nil {
		t.Fatalf("failed to create vacancy: %v", err)
	}

	listQuery := performHandlerRequest(h.List, http.MethodGet, "/vacancies?q=backend", nil, 0, nil)
	if listQuery.Code != http.StatusOK {
		t.Fatalf("expected 200 list with query branch, got %d", listQuery.Code)
	}

	deleteForbidden := performHandlerRequest(h.Delete, http.MethodDelete, "/vacancies/1", nil, candidate.ID, gin.Params{{Key: "id", Value: fmt.Sprintf("%d", vacancy.ID)}})
	if deleteForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 candidate delete forbidden, got %d", deleteForbidden.Code)
	}

	if err := db.Migrator().DropTable(&models.Application{}); err != nil {
		t.Fatalf("failed to drop applications table: %v", err)
	}
	deleteTxError := performHandlerRequest(h.Delete, http.MethodDelete, "/vacancies/1", nil, recruiter.ID, gin.Params{{Key: "id", Value: fmt.Sprintf("%d", vacancy.ID)}})
	if deleteTxError.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 delete transaction error, got %d", deleteTxError.Code)
	}
}

func TestApplicationHandlerErrorBranches(t *testing.T) {
	db := newHandlersTestDB(t)
	h := NewApplicationHandler(db)

	recruiter := models.User{Email: "app.err.recruiter@example.com", Role: "recruiter", PasswordHash: "hash", EmailVerified: true}
	candidate := models.User{Email: "app.err.candidate@example.com", Role: "candidate", PasswordHash: "hash", EmailVerified: true}
	if err := db.Create(&recruiter).Error; err != nil {
		t.Fatalf("failed to create recruiter: %v", err)
	}
	if err := db.Create(&candidate).Error; err != nil {
		t.Fatalf("failed to create candidate: %v", err)
	}

	vacancy := models.Vacancy{
		Title:       "Vacancy App",
		Description: "Desc",
		Location:    "SP",
		WorkModel:   "remoto",
		Status:      "aberta",
		CreatedByID: recruiter.ID,
	}
	if err := db.Create(&vacancy).Error; err != nil {
		t.Fatalf("failed to create vacancy: %v", err)
	}

	candidateOwnedVacancy := models.Vacancy{
		Title:       "Vaga do Candidato",
		Description: "Desc",
		Location:    "SP",
		WorkModel:   "remoto",
		Status:      "aberta",
		CreatedByID: candidate.ID,
	}
	if err := db.Create(&candidateOwnedVacancy).Error; err != nil {
		t.Fatalf("failed to create candidate-owned vacancy: %v", err)
	}

	applyOwn := performHandlerRequest(h.Apply, http.MethodPost, "/vacancies/1/apply", nil, candidate.ID, gin.Params{{Key: "id", Value: fmt.Sprintf("%d", candidateOwnedVacancy.ID)}})
	if applyOwn.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 applying to own vacancy, got %d", applyOwn.Code)
	}

	listMineForbidden := performHandlerRequest(h.ListMine, http.MethodGet, "/applications", nil, recruiter.ID, nil)
	if listMineForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 recruiter listing candidate applications, got %d", listMineForbidden.Code)
	}

	if err := db.Migrator().DropTable(&models.Application{}); err != nil {
		t.Fatalf("failed to drop applications table: %v", err)
	}

	listMineCountError := performHandlerRequest(h.ListMine, http.MethodGet, "/applications", nil, candidate.ID, nil)
	if listMineCountError.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 list mine count error, got %d", listMineCountError.Code)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Vacancy{}, &models.Application{}); err != nil {
		t.Fatalf("failed to recreate tables: %v", err)
	}

	listByVacancyForbidden := performHandlerRequest(h.ListByMyVacancy, http.MethodGet, "/vacancies/1/applications", nil, candidate.ID, gin.Params{{Key: "id", Value: fmt.Sprintf("%d", vacancy.ID)}})
	if listByVacancyForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 candidate listing vacancy applicants, got %d", listByVacancyForbidden.Code)
	}

	if err := db.Migrator().DropTable(&models.Application{}); err != nil {
		t.Fatalf("failed to drop applications table second time: %v", err)
	}
	listByVacancyCountError := performHandlerRequest(h.ListByMyVacancy, http.MethodGet, "/vacancies/1/applications", nil, recruiter.ID, gin.Params{{Key: "id", Value: fmt.Sprintf("%d", vacancy.ID)}})
	if listByVacancyCountError.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 list by vacancy count error, got %d", listByVacancyCountError.Code)
	}
}
