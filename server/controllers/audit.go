package controllers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

// Helper function to insert an audit log entry into MySQL `audit_logs` table
func LogAudit(c *gin.Context, action string, role string, actorName string, actorID uint, status string, details string) {
	if config.DB == nil {
		return
	}

	ip := ""
	if c != nil {
		ip = c.ClientIP()
	}

	audit := models.AuditLog{
		Action:    action,
		Role:      role,
		ActorName: actorName,
		ActorID:   actorID,
		Details:   details,
		Status:    status,
		IPAddress: ip,
		CreatedAt: time.Now(),
	}

	if err := config.DB.Create(&audit).Error; err != nil {
		log.Printf("ERROR: Failed to save audit log: %v\n", err)
	} else {
		log.Printf("📜 AUDIT LOG SAVED: [%s] %s by %s (%s)\n", status, action, actorName, details)
	}
}

// Admin: Get Audit Logs from MySQL (Fast Paginated Fetching)
func GetAuditLogs(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for audit logs"})
		return
	}

	actionFilter := c.Query("action")
	statusFilter := c.Query("status")
	roleFilter := c.Query("role")

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "50")

	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	offset := (page - 1) * limit

	var logs []models.AuditLog
	query := config.DB.Model(&models.AuditLog{}).Order("id desc")

	if actionFilter != "" && actionFilter != "ALL" {
		query = query.Where("action = ?", actionFilter)
	}
	if statusFilter != "" && statusFilter != "ALL" {
		query = query.Where("status = ?", statusFilter)
	}
	if roleFilter != "" && roleFilter != "ALL" {
		query = query.Where("role = ?", roleFilter)
	}

	query.Limit(limit).Offset(offset).Find(&logs)
	c.JSON(http.StatusOK, logs)
}

// Admin: Get HTTP Logs from MySQL (Fast Paginated & Method Filtered)
func GetHTTPLogs(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for http logs"})
		return
	}

	methodFilter := c.Query("method")
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "50")

	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	offset := (page - 1) * limit

	var logs []models.HTTPLog
	query := config.DB.Model(&models.HTTPLog{}).Order("id desc")

	if methodFilter != "" && methodFilter != "ALL" {
		query = query.Where("UPPER(method) = ?", strings.ToUpper(methodFilter))
	}

	query.Limit(limit).Offset(offset).Find(&logs)
	c.JSON(http.StatusOK, logs)
}
