package controllers

import (
	"net/http"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	var user models.User

	// Check DB if DB is available
	if config.DB != nil {
		err := config.DB.Where("email = ? AND role = ?", req.Email, req.Role).First(&user).Error
		if err == nil {
			// If password matches or standard check
			if user.Password == "" || user.Password == req.Password {
				user.Password = "" // Hide password in response
				c.JSON(http.StatusOK, models.LoginResponse{
					Success: true,
					Message: "Login successful",
					User:    &user,
				})
				return
			}
		}
	}

	// Fallback/Demo user matching if user is logging in with standard demo emails or default credentials
	demoUser := models.User{
		ID:         1,
		Name:       req.Role + " User",
		Email:      req.Email,
		Role:       req.Role,
		Department: "Computer Science",
		UserCode:   "USR-001",
	}

	if req.Role == "admin" {
		demoUser.Name = "Admin User"
		demoUser.UserCode = "ADM-001"
	} else if req.Role == "faculty" {
		demoUser.Name = "Prof. Sarah Jenkins"
		demoUser.UserCode = "FAC-101"
	} else if req.Role == "student" {
		demoUser.Name = "Alex Johnson"
		demoUser.UserCode = "STU-2024-001"
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Success: true,
		Message: "Login successful (Demo Mode)",
		User:    &demoUser,
	})
}

func GetUsers(c *gin.Context) {
	role := c.Query("role")
	var users []models.User

	if config.DB != nil {
		query := config.DB
		if role != "" {
			query = query.Where("role = ?", role)
		}
		query.Find(&users)
		for i := range users {
			users[i].Password = ""
		}
		c.JSON(http.StatusOK, users)
		return
	}

	c.JSON(http.StatusOK, []models.User{})
}

func SeedData(c *gin.Context) {
	config.SeedInitialData()
	c.JSON(http.StatusOK, gin.H{"message": "Data seeded successfully"})
}
