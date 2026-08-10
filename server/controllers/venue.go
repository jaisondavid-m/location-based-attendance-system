package controllers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

// Admin: Create Venue in MySQL
func CreateVenue(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for venues"})
		return
	}

	var venue models.Venue
	if err := c.ShouldBindJSON(&venue); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid venue payload"})
		return
	}

	if venue.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Venue name is required"})
		return
	}

	venue.CreatedAt = time.Now()

	if err := config.DB.Create(&venue).Error; err != nil {
		log.Printf("ERROR: Failed to insert venue into MySQL: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store venue in MySQL: " + err.Error()})
		return
	}

	LogAudit(c, "VENUE_CREATED", "admin", "System Admin", 1, "SUCCESS", "Created new venue '"+venue.Name+"' with 4-corner GPS boundary")

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Venue stored successfully in database",
		"venue":   venue,
	})
}

// Admin / App: Get Venues from MySQL
func GetVenues(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for venues"})
		return
	}

	var venues []models.Venue
	config.DB.Order("id desc").Find(&venues)
	c.JSON(http.StatusOK, venues)
}

// Admin: Delete Venue in MySQL
func DeleteVenue(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for venues"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid venue ID"})
		return
	}

	res := config.DB.Delete(&models.Venue{}, id)
	if res.Error != nil {
		log.Printf("ERROR deleting venue from MySQL: %v\n", res.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete venue from database"})
		return
	}

	LogAudit(c, "VENUE_DELETED", "admin", "System Admin", 1, "SUCCESS", fmt.Sprintf("Deleted venue ID %d", id))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Venue deleted from database",
	})
}

// Admin: Update Venue in MySQL
func UpdateVenue(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for venues"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid venue ID"})
		return
	}

	var existingVenue models.Venue
	if err := config.DB.First(&existingVenue, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Venue not found in database"})
		return
	}

	var req models.Venue
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid venue payload"})
		return
	}

	if req.Name != "" {
		existingVenue.Name = req.Name
	}
	existingVenue.Corners = req.Corners

	if err := config.DB.Save(&existingVenue).Error; err != nil {
		log.Printf("ERROR updating venue in MySQL: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update venue in MySQL: " + err.Error()})
		return
	}

	LogAudit(c, "VENUE_UPDATED", "admin", "System Admin", 1, "SUCCESS", fmt.Sprintf("Updated venue '%s' (ID: %d) GPS coordinates", existingVenue.Name, existingVenue.ID))

	log.Printf("🔥 SUCCESS: Updated venue '%s' (ID: %d) in MySQL database!\n", existingVenue.Name, existingVenue.ID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Venue updated successfully in database",
		"venue":   existingVenue,
	})
}
