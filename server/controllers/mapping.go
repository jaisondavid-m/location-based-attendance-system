package controllers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

var inMemFacultyStudentMappings = []models.FacultyStudentMapping{
	{
		ID:          1,
		FacultyID:   2,
		FacultyName: "Prof. Sarah Jenkins",
		StudentID:   4,
		StudentName: "Alex Johnson",
		SubjectName: "Data Structures (CS101)",
		CreatedAt:   time.Now(),
	},
	{
		ID:          2,
		FacultyID:   2,
		FacultyName: "Prof. Sarah Jenkins",
		StudentID:   5,
		StudentName: "Emily Davis",
		SubjectName: "Data Structures (CS101)",
		CreatedAt:   time.Now(),
	},
	{
		ID:          3,
		FacultyID:   3,
		FacultyName: "Dr. Michael Chen",
		StudentID:   5,
		StudentName: "Emily Davis",
		SubjectName: "Linear Algebra (MATH301)",
		CreatedAt:   time.Now(),
	},
}

// Admin: Create Faculty-Student Mapping in MySQL
func CreateFacultyStudentMapping(c *gin.Context) {
	var req models.CreateFacultyStudentMappingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mapping payload"})
		return
	}

	if req.FacultyID == 0 || req.StudentID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "FacultyID and StudentID are required"})
		return
	}

	mapping := models.FacultyStudentMapping{
		FacultyID:   req.FacultyID,
		FacultyName: req.FacultyName,
		StudentID:   req.StudentID,
		StudentName: req.StudentName,
		SubjectName: req.SubjectName,
		CreatedAt:   time.Now(),
	}

	if config.DB != nil {
		if err := config.DB.Create(&mapping).Error; err != nil {
			log.Printf("ERROR: Failed to insert mapping into MySQL: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store mapping in MySQL: " + err.Error()})
			return
		}
		log.Printf("🔥 SUCCESS: Faculty-Student Mapping (ID: %d) stored in MySQL database!\n", mapping.ID)
	} else {
		mapping.ID = uint(len(inMemFacultyStudentMappings) + 1)
		inMemFacultyStudentMappings = append(inMemFacultyStudentMappings, mapping)
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Faculty mapped to Student successfully in database",
		"mapping": mapping,
	})
}

// Admin / App: Get Faculty-Student Mappings from MySQL
func GetFacultyStudentMappings(c *gin.Context) {
	facultyIDStr := c.Query("facultyId")
	studentIDStr := c.Query("studentId")

	if config.DB != nil {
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
		return
	}

	c.JSON(http.StatusOK, inMemFacultyStudentMappings)
}

// Admin: Delete Faculty-Student Mapping in MySQL
func DeleteFacultyStudentMapping(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mapping ID"})
		return
	}

	if config.DB != nil {
		res := config.DB.Delete(&models.FacultyStudentMapping{}, id)
		if res.Error != nil {
			log.Printf("ERROR deleting mapping from MySQL: %v\n", res.Error)
		} else {
			log.Printf("🔥 SUCCESS: Deleted mapping ID %d from MySQL database\n", id)
		}
	} else {
		for i, m := range inMemFacultyStudentMappings {
			if m.ID == uint(id) {
				inMemFacultyStudentMappings = append(inMemFacultyStudentMappings[:i], inMemFacultyStudentMappings[i+1:]...)
				break
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Faculty-Student mapping deleted from database",
	})
}
