package controllers

import (
	"net/http"
	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

// Get all courses from MySQL table `courses`
func GetCourses(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection error"})
		return
	}

	var courses []models.Course
	if err := config.DB.Order("id asc").Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch courses"})
		return
	}

	c.JSON(http.StatusOK, courses)
}

// Create a new course in MySQL table `courses`
func CreateCourse(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection error"})
		return
	}

	var req struct {
		CourseCode string `json:"courseCode" binding:"required"`
		CourseName string `json:"courseName" binding:"required"`
		Department string `json:"department"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Course Code and Course Name are required"})
		return
	}

	dept := req.Department
	if dept == "" {
		dept = "Computer Science"
	}

	course := models.Course{
		CourseCode: req.CourseCode,
		CourseName: req.CourseName,
		Department: dept,
	}

	if err := config.DB.Create(&course).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Course code already exists or failed to store in database"})
		return
	}

	LogAudit(c, "COURSE_CREATED", "admin", "System Admin", 1, "SUCCESS", "Created course "+req.CourseCode+" ("+req.CourseName+")")
	c.JSON(http.StatusCreated, gin.H{"message": "Course created successfully", "course": course})
}

// Delete a course from MySQL table `courses`
func DeleteCourse(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection error"})
		return
	}

	id := c.Param("id")
	if err := config.DB.Delete(&models.Course{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete course"})
		return
	}

	LogAudit(c, "COURSE_DELETED", "admin", "System Admin", 1, "SUCCESS", "Deleted course ID "+id)
	c.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
}
