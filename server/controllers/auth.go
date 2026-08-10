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

	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection unavailable"})
		return
	}

	var user models.User
	err := config.DB.Where("LOWER(email) = LOWER(?) AND role = ?", req.Email, req.Role).First(&user).Error
	if err != nil {
		LogAudit(c, "USER_LOGIN_FAILED", req.Role, req.Email, 0, "FAILED", "Invalid email, role, or user not found")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email, role, or user not found"})
		return
	}

	if user.Password != "" && user.Password != req.Password {
		LogAudit(c, "USER_LOGIN_FAILED", user.Role, user.Name, user.ID, "FAILED", "Invalid password provided")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	LogAudit(c, "USER_LOGIN", user.Role, user.Name, user.ID, "SUCCESS", "User logged in successfully")

	user.Password = "" // Hide password in response
	c.JSON(http.StatusOK, models.LoginResponse{
		Success: true,
		Message: "Login successful",
		User:    &user,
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
