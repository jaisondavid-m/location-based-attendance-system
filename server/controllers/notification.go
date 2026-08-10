package controllers

import (
	"net/http"
	"strconv"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

// Get Notifications for a user (Broadcast + Specific to userId)
func GetNotifications(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection error"})
		return
	}

	userIdStr := c.Query("userId")
	var userId uint = 0
	if userIdStr != "" {
		u, _ := strconv.ParseUint(userIdStr, 10, 32)
		userId = uint(u)
	}

	var notifications []models.Notification
	query := config.DB.Order("id desc")

	if userId > 0 {
		query = query.Where("recipient_type = ? OR recipient_id = ?", "BROADCAST", userId)
	}

	if err := query.Find(&notifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

// Send Notification (Admin Broadcast or Specific Message)
func SendNotification(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection error"})
		return
	}

	var req struct {
		Title         string `json:"title" binding:"required"`
		Message       string `json:"message" binding:"required"`
		RecipientType string `json:"recipientType"` // "BROADCAST" or "SPECIFIC"
		RecipientID   uint   `json:"recipientId"`
		RecipientName string `json:"recipientName"`
		SenderName    string `json:"senderName"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title and message content are required"})
		return
	}

	recType := req.RecipientType
	if recType == "" {
		recType = "BROADCAST"
	}

	recName := req.RecipientName
	if recType == "BROADCAST" || recName == "" {
		recName = "All Users"
	}

	senderName := req.SenderName
	if senderName == "" {
		senderName = "System Admin"
	}

	notif := models.Notification{
		Title:         req.Title,
		Message:       req.Message,
		SenderRole:    "admin",
		SenderName:    senderName,
		RecipientType: recType,
		RecipientID:   req.RecipientID,
		RecipientName: recName,
		IsRead:        false,
		CreatedAt:     time.Now(),
	}

	if err := config.DB.Create(&notif).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store notification in database"})
		return
	}

	LogAudit(c, "NOTIFICATION_SENT", "admin", senderName, 1, "SUCCESS", "Sent notification '"+req.Title+"' to "+recName)
	c.JSON(http.StatusCreated, gin.H{"message": "Notification sent successfully", "notification": notif})
}

// Mark Notification as Read
func MarkNotificationRead(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection error"})
		return
	}

	id := c.Param("id")
	if err := config.DB.Model(&models.Notification{}).Where("id = ?", id).Update("is_read", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}
