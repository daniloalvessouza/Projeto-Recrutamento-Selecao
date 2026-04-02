package main

import (
	"net/http"

	"recrutamento-backend/internal/config"
	"recrutamento-backend/internal/database"
	"recrutamento-backend/internal/handlers"
	"recrutamento-backend/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	env := config.LoadEnv()
	db := database.Connect(env)
	if env.SeedEnabled {
		database.Seed(db)
	}
	router := setupRouter(env, db)
	router.Run(":" + env.Port)
}

func setupRouter(env config.Env, db *gorm.DB) *gin.Engine {
	authHandler := handlers.NewAuthHandler(db, env)
	userProfileHandler := handlers.NewUserProfileHandler(db)
	vacancyHandler := handlers.NewVacancyHandler(db)
	applicationHandler := handlers.NewApplicationHandler(db)
	dashboardHandler := handlers.NewDashboardHandler(db)
	authMiddleware := middleware.NewAuthMiddleware(env)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(env)
	requestLogger := middleware.NewRequestLogger()

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(requestLogger.Handler())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{env.CORSOrigin},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/docs", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusMovedPermanently, "/docs/swagger.html")
	})
	router.Static("/docs", "./docs")

	api := router.Group("/api")
	api.Use(rateLimitMiddleware.Handle())
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/verify-email", authHandler.VerifyEmail)
			auth.POST("/resend-verification", authHandler.ResendVerificationCode)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authMiddleware.RequireAuth(), authHandler.Logout)
			auth.GET("/me", authMiddleware.RequireAuth(), authHandler.Me)
		}

		api.GET("/vacancies", vacancyHandler.List)
		api.GET("/vacancies/:id", vacancyHandler.GetByID)

		protected := api.Group("")
		protected.Use(authMiddleware.RequireAuth())
		{
			protected.POST("/vacancies", vacancyHandler.Create)
			protected.PATCH("/vacancies/:id/status", vacancyHandler.UpdateStatus)
			protected.DELETE("/vacancies/:id", vacancyHandler.Delete)
			protected.GET("/users/me/profile", userProfileHandler.GetMine)
			protected.PUT("/users/me/profile", userProfileHandler.UpdateMine)
			protected.GET("/users/me/vacancies", vacancyHandler.ListMine)
			protected.GET("/users/me/dashboard", dashboardHandler.RecruiterMetrics)
			protected.POST("/vacancies/:id/apply", applicationHandler.Apply)
			protected.GET("/users/me/applications", applicationHandler.ListMine)
			protected.GET("/users/me/vacancies/:id/applications", applicationHandler.ListByMyVacancy)
			protected.PATCH("/applications/:id/status", applicationHandler.UpdateStatus)
		}
	}

	return router
}