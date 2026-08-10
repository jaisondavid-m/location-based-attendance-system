package main

import (
	"log"

	"pcdp-server/config"
	"pcdp-server/controllers"
	"pcdp-server/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Initialize Database Connection
	config.ConnectDatabase()

	// 2. Setup Gin Router
	r := gin.Default()

	// 3. Setup CORS & HTTP Logger Middleware
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(corsConfig))
	r.Use(middleware.HTTPLogger())

	// Health Check Root Endpoints
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "PCDP Location-Based Attendance Go API is running!"})
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "database": "connected"})
	})

	// 4. API Endpoints
	api := r.Group("/api")
	{
		// Authentication & Users
		api.POST("/login", controllers.Login)
		api.GET("/users", controllers.GetUsers)
		api.POST("/users", controllers.CreateUser) // Admin creates user
		api.POST("/seed", controllers.SeedData)

		// Admin Faculty-Student Mapping Constraints & Courses
		api.GET("/courses", controllers.GetCourses)
		api.POST("/courses", controllers.CreateCourse)
		api.DELETE("/courses/:id", controllers.DeleteCourse)
		api.POST("/admin/faculty-student-mappings", controllers.CreateFacultyStudentMapping)
		api.GET("/admin/faculty-student-mappings", controllers.GetFacultyStudentMappings)
		api.DELETE("/admin/faculty-student-mappings/:id", controllers.DeleteFacultyStudentMapping)
		api.POST("/admin/venues", controllers.CreateVenue)
		api.GET("/admin/venues", controllers.GetVenues)
		api.PUT("/admin/venues/:id", controllers.UpdateVenue)
		api.DELETE("/admin/venues/:id", controllers.DeleteVenue)

		// Faculty Endpoints
		api.POST("/faculty/otp/generate", controllers.GenerateOTP)
		api.GET("/faculty/otp", controllers.GetFacultyOTPs)

		// Student Endpoints
		api.POST("/student/otp/verify", controllers.VerifyOTP)
		api.GET("/student/otp", controllers.GetStudentOTPs)

		// Notifications & Messaging
		api.GET("/notifications", controllers.GetNotifications)
		api.POST("/notifications", controllers.SendNotification)
		api.PUT("/notifications/:id/read", controllers.MarkNotificationRead)

		// Attendance, Audit Logs & Mappings Overview
		api.GET("/admin/otp-mappings", controllers.GetAllOTPMappings)
		api.DELETE("/admin/otp-mappings/:id", controllers.DeleteOTPMapping)
		api.GET("/admin/audit-logs", controllers.GetAuditLogs)
		api.GET("/admin/http-logs", controllers.GetHTTPLogs)
	}

	log.Println("PCDP Backend Go Gin server starting on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
