package handlers

import (
	"net/http"
	"time"

	"recrutamento-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	db *gorm.DB
}

type statusCountRow struct {
	Status string
	Count  int64
}

type vacancyCountRow struct {
	VacancyID uint
	Title     string
	Count     int64
}

type timelineCountRow struct {
	Day   string
	Count int64
}

func NewDashboardHandler(db *gorm.DB) DashboardHandler {
	return DashboardHandler{db: db}
}

func (h DashboardHandler) RecruiterMetrics(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem visualizar o dashboard"})
		return
	}

	recruiterID := getUserIDFromContext(ctx)

	totalVacancies := h.countVacancies(recruiterID)
	totalApplications := h.countApplications(recruiterID)
	statusRows := h.groupByStatus(recruiterID)
	topVacancies := h.groupByVacancy(recruiterID)
	timeline := h.applicationsTimeline(recruiterID, 7)

	ctx.JSON(http.StatusOK, gin.H{
		"kpis": gin.H{
			"totalVacancies":    totalVacancies,
			"totalApplications": totalApplications,
		},
		"funnel":      buildFunnel(statusRows),
		"byVacancy":   topVacancies,
		"timelineDays": timeline,
	})
}

func (h DashboardHandler) countVacancies(recruiterID uint) int64 {
	var total int64
	h.db.Model(&models.Vacancy{}).Where("created_by_id = ?", recruiterID).Count(&total)
	return total
}

func (h DashboardHandler) countApplications(recruiterID uint) int64 {
	var total int64
	h.db.Model(&models.Application{}).
		Joins("JOIN vacancies ON vacancies.id = applications.vacancy_id").
		Where("vacancies.created_by_id = ?", recruiterID).
		Count(&total)
	return total
}

func (h DashboardHandler) groupByStatus(recruiterID uint) []statusCountRow {
	rows := make([]statusCountRow, 0)
	h.db.Model(&models.Application{}).
		Select("applications.status AS status, COUNT(*) AS count").
		Joins("JOIN vacancies ON vacancies.id = applications.vacancy_id").
		Where("vacancies.created_by_id = ?", recruiterID).
		Group("applications.status").
		Scan(&rows)
	return rows
}

func (h DashboardHandler) groupByVacancy(recruiterID uint) []gin.H {
	rows := make([]vacancyCountRow, 0)
	h.db.Model(&models.Application{}).
		Select("vacancies.id AS vacancy_id, vacancies.title AS title, COUNT(*) AS count").
		Joins("JOIN vacancies ON vacancies.id = applications.vacancy_id").
		Where("vacancies.created_by_id = ?", recruiterID).
		Group("vacancies.id, vacancies.title").
		Order("count DESC").
		Limit(10).
		Scan(&rows)

	response := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		response = append(response, gin.H{
			"vacancyId": row.VacancyID,
			"title":     row.Title,
			"count":     row.Count,
		})
	}

	return response
}

func (h DashboardHandler) applicationsTimeline(recruiterID uint, days int) []gin.H {
	rows := make([]timelineCountRow, 0)

	h.db.Model(&models.Application{}).
		Select("TO_CHAR(applications.created_at::date, 'YYYY-MM-DD') AS day, COUNT(*) AS count").
		Joins("JOIN vacancies ON vacancies.id = applications.vacancy_id").
		Where("vacancies.created_by_id = ?", recruiterID).
		Where("applications.created_at >= ?", time.Now().AddDate(0, 0, -(days-1)).Truncate(24*time.Hour)).
		Group("applications.created_at::date").
		Order("applications.created_at::date ASC").
		Scan(&rows)

	byDay := make(map[string]int64, len(rows))
	for _, row := range rows {
		byDay[row.Day] = row.Count
	}

	timeline := make([]gin.H, 0, days)
	start := time.Now().AddDate(0, 0, -(days - 1))
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		timeline = append(timeline, gin.H{
			"day":   day,
			"count": byDay[day],
		})
	}

	return timeline
}

func buildFunnel(rows []statusCountRow) []gin.H {
	ordered := []string{"aplicado", "triagem", "entrevista", "teste", "oferta", "aprovado", "reprovado"}
	labels := map[string]string{
		"aplicado":   "Aplicado",
		"triagem":    "Triagem",
		"entrevista": "Entrevista",
		"teste":      "Teste",
		"oferta":     "Oferta",
		"aprovado":   "Aprovado",
		"reprovado":  "Reprovado",
	}

	byStatus := make(map[string]int64, len(rows))
	for _, row := range rows {
		byStatus[row.Status] = row.Count
	}

	funnel := make([]gin.H, 0, len(ordered))
	for _, status := range ordered {
		funnel = append(funnel, gin.H{
			"status": status,
			"label":  labels[status],
			"count":  byStatus[status],
		})
	}

	return funnel
}
