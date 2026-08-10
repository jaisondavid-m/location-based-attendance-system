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

// Admin: Create Faculty-Student Mapping in MySQL
func CreateFacultyStudentMapping(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for mappings"})
		return
	}

	var req models.CreateFacultyStudentMappingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mapping payload"})
		return
	}

	if req.FacultyID == 0 || req.StudentID == 0 || req.VenueID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "FacultyID, StudentID and VenueID are required"})
		return
	}

	var venue models.Venue
	if err := config.DB.First(&venue, req.VenueID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Selected venue does not exist"})
		return
	}

	mapping := models.FacultyStudentMapping{
		FacultyID:   req.FacultyID,
		FacultyName: req.FacultyName,
		StudentID:   req.StudentID,
		StudentName: req.StudentName,
		SubjectName: req.SubjectName,
		VenueID:     venue.ID,
		VenueName:   venue.Name,
		CreatedAt:   time.Now(),
	}

	if err := config.DB.Create(&mapping).Error; err != nil {
		log.Printf("ERROR: Failed to insert mapping into MySQL: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store mapping in MySQL: " + err.Error()})
		return
	}
	LogAudit(c, "MAPPING_CREATED", "admin", "System Admin", 1, "SUCCESS", fmt.Sprintf("Mapped faculty '%s' to student '%s' for subject '%s' in venue '%s'", mapping.FacultyName, mapping.StudentName, mapping.SubjectName, mapping.VenueName))
	log.Printf("🔥 SUCCESS: Faculty-Student Mapping (ID: %d) stored in MySQL database!\n", mapping.ID)

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Faculty mapped to Student successfully in database",
		"mapping": mapping,
	})
}

// Admin / App: Get Faculty-Student Mappings from MySQL
func GetFacultyStudentMappings(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for mappings"})
		return
	}

	facultyIDStr := c.Query("facultyId")
	studentIDStr := c.Query("studentId")

	var mappings []models.FacultyStudentMapping
	query := config.DB.Order("id desc")
	if facultyIDStr != "" {
		fID, _ := strconv.Atoi(facultyIDStr)
		query = query.Where("faculty_id = ?", fID)
	}
	if studentIDStr != "" {
		sID, _ := strconv.Atoi(studentIDStr)
		query = query.Where("student_id = ?", sID)
	}
	query.Find(&mappings)
	c.JSON(http.StatusOK, mappings)

}

// Admin: Delete Faculty-Student Mapping in MySQL
func DeleteFacultyStudentMapping(c *gin.Context) {
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for mappings"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mapping ID"})
		return
	}

	res := config.DB.Delete(&models.FacultyStudentMapping{}, id)
	if res.Error != nil {
		log.Printf("ERROR deleting mapping from MySQL: %v\n", res.Error)
	} else {
		LogAudit(c, "MAPPING_DELETED", "admin", "System Admin", 1, "SUCCESS", fmt.Sprintf("Deleted faculty-student mapping ID %d", id))
		log.Printf("🔥 SUCCESS: Deleted mapping ID %d from MySQL database\n", id)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Faculty-Student mapping deleted from database",
	})
}
