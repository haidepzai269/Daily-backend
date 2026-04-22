package main

import (
	"context"
	"log"
	"os"
	"time"

	"dailyreport/internal/handler"
	"dailyreport/internal/middleware"
	"dailyreport/internal/repository"
	"dailyreport/internal/worker"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load config from .env in backend directory
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found in current directory, relying on system env vars")
	}

	// Connect Database
	// We only log the error but don't crash here to let the server start even if DB is not configured yet
	if err := repository.ConnectDB(); err != nil {
		log.Printf("DB connection error: %v\n", err)
	} else {
		defer repository.CloseDB()
	}

	// Connect Redis
	if err := repository.ConnectRedis(); err != nil {
		log.Printf("Redis connection error: %v\n", err)
	} else {
		defer repository.CloseRedis()
		// Initialize Bloom Filter
		if err := repository.InitializeBloomFilter(context.Background()); err != nil {
			log.Printf("Bloom Filter initialization error: %v\n", err)
		}
	}

	// Start WebSocket Hub
	go handler.WSHub.Run()
	// Start SSE Broker
	go handler.DashboardBroker.Start()

	// Start Cleanup Cronjob
	worker.StartCleanupCron()
	// Start Report Worker (v3.0 logic)
	worker.StartReportWorker()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/api/health", func(c *gin.Context) {
		dbStatus := "disconnected"
		if repository.DB != nil {
			dbStatus = "connected"
		}

		redisStatus := "disconnected"
		if repository.RedisClient != nil {
			redisStatus = "connected"
		}

		c.JSON(200, gin.H{
			"status": "ok",
			"db":     dbStatus,
			"redis":  redisStatus,
		})
	})

	api := r.Group("/api/v1")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/login", handler.Login)
			authGroup.POST("/check-email", handler.CheckEmail)
			authGroup.GET("/me", middleware.RequireAuth(), handler.GetMe)
		}

		deptGroup := api.Group("/departments")
		{
			deptGroup.GET("", handler.GetDepartments)
		}

		reportGroup := api.Group("/reports")
		reportGroup.Use(middleware.RequireAuth())
		{
			reportGroup.POST("", handler.SubmitReport)
			reportGroup.PATCH("/today", handler.UpdateTodayTasks)
			reportGroup.GET("/today-status", handler.GetTodayStatus)
			reportGroup.GET("/dashboard", handler.GetDashboardData)
			reportGroup.GET("/me", handler.GetMyReports)
		}

		exceptionGroup := api.Group("/exceptions")
		exceptionGroup.Use(middleware.RequireAuth())
		{
			exceptionGroup.POST("", handler.ApplyException)
			exceptionGroup.GET("/me", handler.GetMyExceptions)
		}

		api.GET("/ws", handler.HandleWebSocket)
		api.GET("/sse", handler.DashboardBroker.HandleSSE)

		penaltyGroup := api.Group("/penalties")
		penaltyGroup.Use(middleware.RequireAuth())
		{
			penaltyGroup.GET("/me", handler.GetMyPenalties)
		}

		adminGroup := api.Group("/admin")
		adminGroup.Use(middleware.RequireAuth())
		{
			adminGroup.GET("/dashboard", handler.GetAdminDashboardData)
			adminGroup.GET("/reports", handler.GetAdminReports)
			adminGroup.GET("/exceptions", handler.AdminListExceptions)
			adminGroup.PATCH("/exceptions/:id", handler.AdminReviewException)
			adminGroup.GET("/penalties/stats", handler.GetAdminPenaltyStats)
			adminGroup.GET("/penalties", handler.GetAdminPenalties)
			adminGroup.PATCH("/penalties/:id", handler.WaivePenalty)
			adminGroup.GET("/export/reports", handler.ExportReports)

			// User & Department CRUD (Soft Delete & Restore)
			adminGroup.GET("/users", handler.ListUsers)
			adminGroup.PATCH("/users/:id", handler.UpdateUser)
			adminGroup.DELETE("/users/:id", handler.DeleteUser)
			adminGroup.POST("/users/:id/restore", handler.RestoreUser)
			
			adminGroup.GET("/departments", handler.ListDepartmentsAdmin)
			adminGroup.DELETE("/departments/:id", handler.DeleteDepartment)
			adminGroup.POST("/departments/:id/restore", handler.RestoreDepartment)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s\n", port)
	r.Run(":" + port)
}
