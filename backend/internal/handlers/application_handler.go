package handlers

import (
	"errors"
	"net/http"
	"strings"

	"recrutamento-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var allowedApplicationStatuses = map[string]struct{}{
	"aplicado":   {},
	"triagem":    {},
	"entrevista": {},
	"teste":      {},
	"oferta":     {},
	"aprovado":   {},
	"reprovado":  {},
}

type ApplicationHandler struct {
	db *gorm.DB
}

type updateApplicationStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewApplicationHandler(db *gorm.DB) ApplicationHandler {
	return ApplicationHandler{db: db}
}

func (h ApplicationHandler) Apply(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "candidate") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas candidatos podem se candidatar"})
		return
	}

	userID := getUserIDFromContext(ctx)

	var vacancy models.Vacancy
	if err := h.db.First(&vacancy, ctx.Param("id")).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "vaga não encontrada"})
		return
	}

	if vacancy.CreatedByID == userID {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "você não pode se candidatar à sua própria vaga"})
		return
	}

	application := models.Application{
		UserID:    userID,
		VacancyID: vacancy.ID,
		Status:    "aplicado",
	}

	if err := h.db.Create(&application).Error; err != nil {
		ctx.JSON(http.StatusConflict, gin.H{"error": "você já se candidatou a esta vaga"})
		return
	}

	h.db.Preload("Vacancy").Preload("Vacancy.CreatedBy").First(&application, application.ID)
	ctx.JSON(http.StatusCreated, gin.H{"application": toApplicationResponse(application)})
}

func (h ApplicationHandler) ListMine(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "candidate") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas candidatos podem visualizar suas candidaturas"})
		return
	}

	page, pageSize, offset := getPaginationParams(ctx)
	var applications []models.Application
	var total int64
	statement := h.db.
		Preload("User").
		Preload("Vacancy").
		Preload("Vacancy.CreatedBy").
		Where("user_id = ?", getUserIDFromContext(ctx)).
		Order("created_at desc")

	if err := statement.Model(&models.Application{}).Count(&total).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao contar candidaturas"})
		return
	}

	if err := statement.Limit(pageSize).Offset(offset).Find(&applications).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar candidaturas"})
		return
	}

	response := make([]gin.H, 0, len(applications))
	for _, application := range applications {
		response = append(response, toApplicationResponse(application))
	}

	ctx.JSON(http.StatusOK, gin.H{"applications": response, "pagination": newPaginationMeta(page, pageSize, total)})
}

func (h ApplicationHandler) ListByMyVacancy(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem visualizar inscritos"})
		return
	}

	userID := getUserIDFromContext(ctx)
	page, pageSize, offset := getPaginationParams(ctx)

	var vacancy models.Vacancy
	if err := h.db.First(&vacancy, ctx.Param("id")).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "vaga não encontrada"})
		return
	}

	if vacancy.CreatedByID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "você não pode visualizar candidaturas desta vaga"})
		return
	}

	var applications []models.Application
	var total int64
	statement := h.db.
		Preload("User").
		Preload("Vacancy").
		Preload("Vacancy.CreatedBy").
		Where("vacancy_id = ?", vacancy.ID).
		Order("created_at desc")

	if err := statement.Model(&models.Application{}).Count(&total).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao contar candidaturas da vaga"})
		return
	}

	if err := statement.Limit(pageSize).Offset(offset).Find(&applications).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar candidaturas da vaga"})
		return
	}

	response := make([]gin.H, 0, len(applications))
	for _, application := range applications {
		response = append(response, toApplicationResponse(application))
	}

	ctx.JSON(http.StatusOK, gin.H{"applications": response, "pagination": newPaginationMeta(page, pageSize, total)})
}

func (h ApplicationHandler) UpdateStatus(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem atualizar etapas"})
		return
	}

	userID := getUserIDFromContext(ctx)

	var request updateApplicationStatusRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	status := normalizeApplicationStatus(request.Status)
	if !isAllowedApplicationStatus(status) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "etapa inválida"})
		return
	}

	var application models.Application
	if err := h.db.
		Preload("User").
		Preload("Vacancy").
		Preload("Vacancy.CreatedBy").
		First(&application, ctx.Param("id")).Error; err != nil {
		if isNotFoundError(err) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "candidatura não encontrada"})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar candidatura"})
		return
	}

	if application.Vacancy.CreatedByID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "você não pode atualizar esta candidatura"})
		return
	}

	application.Status = status
	if err := h.db.Save(&application).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao atualizar etapa"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"application": toApplicationResponse(application)})
}

func toApplicationResponse(application models.Application) gin.H {
	return gin.H{
		"id":        application.ID,
		"status":    application.Status,
		"createdAt": application.CreatedAt,
		"updatedAt": application.UpdatedAt,
		"candidate": gin.H{
			"id":              application.User.ID,
			"email":           application.User.Email,
			"fullName":        application.User.FullName,
			"phone":           application.User.Phone,
			"location":        application.User.Location,
			"headline":        application.User.Headline,
			"summary":         application.User.Summary,
			"skills":          application.User.Skills,
			"experienceYears": application.User.ExperienceYears,
			"education":       application.User.Education,
			"portfolioUrl":    application.User.PortfolioURL,
			"linkedinUrl":     application.User.LinkedinURL,
			"avatarUrl":       application.User.AvatarURL,
		},
		"vacancy": gin.H{
			"id":          application.Vacancy.ID,
			"title":       application.Vacancy.Title,
			"description": application.Vacancy.Description,
			"location":    application.Vacancy.Location,
			"workModel":   application.Vacancy.WorkModel,
			"createdBy": gin.H{
				"id":    application.Vacancy.CreatedBy.ID,
				"email": application.Vacancy.CreatedBy.Email,
			},
		},
	}
}

func isNotFoundError(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func normalizeApplicationStatus(status string) string {
	return strings.TrimSpace(strings.ToLower(status))
}

func isAllowedApplicationStatus(status string) bool {
	_, ok := allowedApplicationStatuses[status]
	return ok
}