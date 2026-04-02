package database

import (
	"fmt"
	"testing"

	"recrutamento-backend/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newSeedTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
	return db
}

func TestBuildAdditionalVacancies(t *testing.T) {
	vacancies := buildAdditionalVacancies(10)
	if len(vacancies) != 40 {
		t.Fatalf("expected 40 vacancies, got %d", len(vacancies))
	}
	if vacancies[0].CreatedByID != 10 {
		t.Fatalf("expected recruiter id 10, got %d", vacancies[0].CreatedByID)
	}
}

func TestBuildSecondRecruiterVacancies(t *testing.T) {
	vacancies := buildSecondRecruiterVacancies(20)
	if len(vacancies) != 15 {
		t.Fatalf("expected 15 vacancies, got %d", len(vacancies))
	}
	if vacancies[0].CreatedByID != 20 {
		t.Fatalf("expected recruiter id 20, got %d", vacancies[0].CreatedByID)
	}
}

func TestSeedCreatesDataAndIsIdempotent(t *testing.T) {
	db := newSeedTestDB(t)

	Seed(db)

	var usersCount int64
	var vacanciesCount int64
	var applicationsCount int64
	db.Model(&models.User{}).Count(&usersCount)
	db.Model(&models.Vacancy{}).Count(&vacanciesCount)
	db.Model(&models.Application{}).Count(&applicationsCount)

	if usersCount < 10 || vacanciesCount < 20 || applicationsCount < 10 {
		t.Fatalf("unexpected seeded counts users=%d vacancies=%d applications=%d", usersCount, vacanciesCount, applicationsCount)
	}

	Seed(db)

	var usersCountAfter int64
	var vacanciesCountAfter int64
	var applicationsCountAfter int64
	db.Model(&models.User{}).Count(&usersCountAfter)
	db.Model(&models.Vacancy{}).Count(&vacanciesCountAfter)
	db.Model(&models.Application{}).Count(&applicationsCountAfter)

	if usersCountAfter != usersCount || vacanciesCountAfter != vacanciesCount || applicationsCountAfter != applicationsCount {
		t.Fatalf("seed should be idempotent, before=(%d,%d,%d), after=(%d,%d,%d)", usersCount, vacanciesCount, applicationsCount, usersCountAfter, vacanciesCountAfter, applicationsCountAfter)
	}
}

func TestEnsureApplicationWithStatusUpdatesExisting(t *testing.T) {
	db := newSeedTestDB(t)

	recruiter := ensureUser(db, defaultRecruiter)
	candidate := ensureUser(db, defaultCandidate)
	vacancy := ensureVacancy(db, models.Vacancy{Title: "Vaga Teste", Description: "Desc", Location: "SP", WorkModel: "remoto", CreatedByID: recruiter.ID})

	ensureApplicationWithStatus(db, candidate.ID, vacancy.ID, "aplicado")
	ensureApplicationWithStatus(db, candidate.ID, vacancy.ID, "entrevista")

	var app models.Application
	if err := db.Where("user_id = ? AND vacancy_id = ?", candidate.ID, vacancy.ID).First(&app).Error; err != nil {
		t.Fatalf("application not found: %v", err)
	}
	if app.Status != "entrevista" {
		t.Fatalf("expected updated status entrevista, got %s", app.Status)
	}
}

func TestSeedCandidateApplicationsForVacanciesHandlesEmptyInputs(t *testing.T) {
	db := newSeedTestDB(t)
	seedCandidateApplicationsForVacancies(db, nil, nil, nil)
}
