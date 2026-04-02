package handlers

import (
	"net/http"
	"strings"

	"recrutamento-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type VacancyHandler struct {
	db *gorm.DB
}

type vacancyRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Location    string `json:"location" binding:"required"`
	WorkModel   string `json:"workModel" binding:"required"`
}

type updateVacancyStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewVacancyHandler(db *gorm.DB) VacancyHandler {
	return VacancyHandler{db: db}
}

func (h VacancyHandler) Create(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem cadastrar vagas"})
		return
	}

	var request vacancyRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	vacancy := models.Vacancy{
		Title:       strings.TrimSpace(request.Title),
		Description: strings.TrimSpace(request.Description),
		Location:    strings.TrimSpace(request.Location),
		WorkModel:   strings.TrimSpace(request.WorkModel),
		Status:      "aberta",
		CreatedByID: getUserIDFromContext(ctx),
	}

	if err := h.db.Create(&vacancy).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao criar vaga"})
		return
	}

	h.db.Preload("CreatedBy").First(&vacancy, vacancy.ID)
	ctx.JSON(http.StatusCreated, gin.H{"vacancy": toVacancyResponse(vacancy, false)})
}

func (h VacancyHandler) List(ctx *gin.Context) {
	query := strings.TrimSpace(ctx.Query("q"))
	page, pageSize, offset := getPaginationParams(ctx)

	var vacancies []models.Vacancy
	var total int64
	statement := h.db.Preload("CreatedBy").Order("created_at desc")
	statement = statement.Where("status = ?", "aberta")
	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		statement = statement.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ? OR LOWER(location) LIKE ?", like, like, like)
	}

	if err := statement.Model(&models.Vacancy{}).Count(&total).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao contar vagas"})
		return
	}

	if err := statement.Limit(pageSize).Offset(offset).Find(&vacancies).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar vagas"})
		return
	}

	response := make([]gin.H, 0, len(vacancies))
	for _, vacancy := range vacancies {
		response = append(response, toVacancyResponse(vacancy, false))
	}

	ctx.JSON(http.StatusOK, gin.H{"vacancies": response, "pagination": newPaginationMeta(page, pageSize, total)})
}

func (h VacancyHandler) GetByID(ctx *gin.Context) {
	var vacancy models.Vacancy
	if err := h.db.Preload("CreatedBy").Preload("Applications").First(&vacancy, ctx.Param("id")).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "vaga não encontrada"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"vacancy": toVacancyResponse(vacancy, true)})
}

func (h VacancyHandler) ListMine(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem acessar suas vagas"})
		return
	}

	page, pageSize, offset := getPaginationParams(ctx)
	var vacancies []models.Vacancy
	var total int64
	statement := h.db.Preload("CreatedBy").Where("created_by_id = ?", getUserIDFromContext(ctx)).Order("created_at desc")
	statement = statement.Preload("Applications")
	if err := statement.Model(&models.Vacancy{}).Count(&total).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao contar suas vagas"})
		return
	}
	if err := statement.Limit(pageSize).Offset(offset).Find(&vacancies).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar suas vagas"})
		return
	}

	response := make([]gin.H, 0, len(vacancies))
	for _, vacancy := range vacancies {
		response = append(response, toVacancyResponse(vacancy, true))
	}

	ctx.JSON(http.StatusOK, gin.H{"vacancies": response, "pagination": newPaginationMeta(page, pageSize, total)})
}

func (h VacancyHandler) UpdateStatus(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem atualizar status da vaga"})
		return
	}

	var request updateVacancyStatusRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos"})
		return
	}

	status := strings.ToLower(strings.TrimSpace(request.Status))
	if status != "aberta" && status != "concluida" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "status inválido"})
		return
	}

	var vacancy models.Vacancy
	if err := h.db.Preload("CreatedBy").First(&vacancy, ctx.Param("id")).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "vaga não encontrada"})
		return
	}

	if vacancy.CreatedByID != getUserIDFromContext(ctx) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "você não pode atualizar esta vaga"})
		return
	}

	vacancy.Status = status
	if err := h.db.Save(&vacancy).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao atualizar status da vaga"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"vacancy": toVacancyResponse(vacancy, false)})
}

func (h VacancyHandler) Delete(ctx *gin.Context) {
	if !isCurrentUserRole(h.db, ctx, "recruiter") {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "apenas recrutadores podem excluir vagas"})
		return
	}

	var vacancy models.Vacancy
	if err := h.db.First(&vacancy, ctx.Param("id")).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "vaga não encontrada"})
		return
	}

	if vacancy.CreatedByID != getUserIDFromContext(ctx) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "você não pode excluir esta vaga"})
		return
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("vacancy_id = ?", vacancy.ID).Delete(&models.Application{}).Error; err != nil {
			return err
		}

		if err := tx.Delete(&vacancy).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao excluir vaga"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "vaga excluída com sucesso"})
}

func toVacancyResponse(vacancy models.Vacancy, withApplications bool) gin.H {
	response := gin.H{
		"id":          vacancy.ID,
		"title":       vacancy.Title,
		"description": vacancy.Description,
		"location":    vacancy.Location,
		"workModel":   vacancy.WorkModel,
		"status":      vacancy.Status,
		"createdAt":   vacancy.CreatedAt,
		"createdBy": gin.H{
			"id":    vacancy.CreatedBy.ID,
			"email": vacancy.CreatedBy.Email,
		},
	}

	if withApplications {
		response["applicationsCount"] = len(vacancy.Applications)
	}

	return response
}