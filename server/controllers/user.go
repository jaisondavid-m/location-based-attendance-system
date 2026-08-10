package controllers

import (
	"log"
	"net/http"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

var inMemUsers = []models.User{}

// Admin: Create new Student or Faculty user in MySQL
func CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user creation request"})
		return
	}

	if req.Role != "faculty" && req.Role != "student" && req.Role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role must be 'student' or 'faculty'"})
		return
	}

	if req.Name == "" || req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name and Email are required"})
		return
	}

	pass := req.Password
	if pass == "" {
		pass = "123456"
	}

	newUser := models.User{
		Name:       req.Name,
		Email:      req.Email,
		Password:   pass,
		Role:       req.Role,
		Department: req.Department,
		UserCode:   req.UserCode,
		CreatedAt:  time.Now(),
	}

	if config.DB != nil {
		if err := config.DB.Create(&newUser).Error; err != nil {
			log.Printf("ERROR: Failed to insert user into MySQL: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store user in MySQL: " + err.Error()})
			return
		}
		log.Printf("🔥 SUCCESS: User %s (ID: %d) stored in MySQL database `pcdp_app`!\n", newUser.Email, newUser.ID)
	} else {
		newUser.ID = uint(len(inMemUsers) + 1)
		inMemUsers = append(inMemUsers, newUser)
	}

	newUser.Password = "" // Hide password in response
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "User created and stored in database successfully",
		"user":    newUser,
	})
}
