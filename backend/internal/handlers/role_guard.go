package handlers

import (
	"recrutamento-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func isCurrentUserRole(db *gorm.DB, ctx *gin.Context, expectedRole string) bool {
	userID := getUserIDFromContext(ctx)

	var user models.User
	if err := db.Select("id", "role").First(&user, userID).Error; err != nil {
		return false
	}

	return user.Role == expectedRole
}
