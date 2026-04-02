package handlers

import (
	"net/http"
	"strings"

	"recrutamento-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserProfileHandler struct {
	db *gorm.DB
}

type userProfileRequest struct {
	FullName        string `json:"fullName"`
	Phone           string `json:"phone"`
	Location        string `json:"location"`
	Headline        string `json:"headline"`
	Summary         string `json:"summary"`
	Skills          string `json:"skills"`
	ExperienceYears int    `json:"experienceYears"`
	Education       string `json:"education"`
	PortfolioURL    string `json:"portfolioUrl"`
	LinkedinURL     string `json:"linkedinUrl"`
	AvatarURL       string `json:"avatarUrl"`
}

func NewUserProfileHandler(db *gorm.DB) UserProfileHandler {
	return UserProfileHandler{db: db}
}

func (h UserProfileHandler) GetMine(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "usuario nao encontrado"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"profile": toUserProfileResponse(user)})
}

func (h UserProfileHandler) UpdateMine(ctx *gin.Context) {
	userID := getUserIDFromContext(ctx)

	var request userProfileRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dados invalidos"})
		return
	}

	if request.ExperienceYears < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "anos de experiencia invalido"})
		return
	}

	updates := map[string]any{
		"full_name":        strings.TrimSpace(request.FullName),
		"phone":            strings.TrimSpace(request.Phone),
		"location":         strings.TrimSpace(request.Location),
		"headline":         strings.TrimSpace(request.Headline),
		"summary":          strings.TrimSpace(request.Summary),
		"skills":           strings.TrimSpace(request.Skills),
		"experience_years": request.ExperienceYears,
		"education":        strings.TrimSpace(request.Education),
		"portfolio_url":    strings.TrimSpace(request.PortfolioURL),
		"linkedin_url":     strings.TrimSpace(request.LinkedinURL),
		"avatar_url":       strings.TrimSpace(request.AvatarURL),
	}

	if err := h.db.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao salvar perfil"})
		return
	}

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "usuario nao encontrado"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"profile": toUserProfileResponse(user)})
}

func toUserProfileResponse(user models.User) gin.H {
	return gin.H{
		"id":              user.ID,
		"email":           user.Email,
		"role":            user.Role,
		"fullName":        user.FullName,
		"phone":           user.Phone,
		"location":        user.Location,
		"headline":        user.Headline,
		"summary":         user.Summary,
		"skills":          user.Skills,
		"experienceYears": user.ExperienceYears,
		"education":       user.Education,
		"portfolioUrl":    user.PortfolioURL,
		"linkedinUrl":     user.LinkedinURL,
		"avatarUrl":       user.AvatarURL,
		"createdAt":       user.CreatedAt,
		"updatedAt":       user.UpdatedAt,
	}
}