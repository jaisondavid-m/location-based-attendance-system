package controllers

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

var (
	inMemOTPs = []models.OTP{
		{
			ID:            101,
			FacultyID:     2,
			FacultyName:   "Prof. Sarah Jenkins",
			SessionNumber: 1,
			CourseCode:    "CS101",
			CourseName:    "Data Structures & Algorithms",
			OTPCode:       "849201",
			ExpiryTime:    time.Now().Add(7 * time.Second),
			IsActive:      true,
			CreatedAt:     time.Now(),
		},
	}
	inMemOTPMappings = []models.OTPMapping{
		{
			ID:            1,
			OTPID:         101,
			FacultyID:     2,
			FacultyName:   "Prof. Sarah Jenkins",
			StudentID:     4,
			StudentName:   "Alex Johnson",
			SessionNumber: 1,
			CourseCode:    "CS101",
			CourseName:    "Data Structures & Algorithms",
			OTPCode:       "849201",
			Status:        "VERIFIED",
			CreatedAt:     time.Now().Add(-1 * time.Hour),
			VerifiedAt:    time.Now().Add(-55 * time.Minute),
		},
	}
)

func generateRandom6Digit() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%06d", r.Intn(1000000))
}

// Faculty: Generate OTP valid for 7 SECONDS ONLY
func GenerateOTP(c *gin.Context) {
	var req models.GenerateOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	sessionNum := req.SessionNumber
	if sessionNum < 1 || sessionNum > 7 {
		sessionNum = 1
	}

	// VALIDITY DURATION IS STRICTLY 7 SECONDS
	durationSeconds := 7

	otpCode := generateRandom6Digit()
	now := time.Now()
	expiry := now.Add(time.Duration(durationSeconds) * time.Second)

	facultyName := req.FacultyName
	if facultyName == "" {
		facultyName = "Faculty Staff"
	}

	courseCode := req.CourseCode
	if courseCode == "" {
		courseCode = "CS101"
	}

	courseName := req.CourseName
	if courseName == "" {
		courseName = "Session Class"
	}

	otp := models.OTP{
		FacultyID:     req.FacultyID,
		FacultyName:   facultyName,
		SessionNumber: sessionNum,
		CourseCode:    courseCode,
		CourseName:    courseName,
		OTPCode:       otpCode,
		ExpiryTime:    expiry,
		IsActive:      true,
		CreatedAt:     now,
	}

	if config.DB != nil {
		// Deactivate older active OTPs for same faculty
		config.DB.Model(&models.OTP{}).
			Where("faculty_id = ?", req.FacultyID).
			Update("is_active", false)

		if err := config.DB.Create(&otp).Error; err != nil {
			log.Printf("ERROR: Failed to insert 7s OTP into MySQL: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store OTP in database: " + err.Error()})
			return
		}
		log.Printf("🔥 SUCCESS: Generated 7-second OTP %s (Session %d) stored in MySQL!\n", otp.OTPCode, otp.SessionNumber)
	} else {
		otp.ID = uint(len(inMemOTPs) + 1)
		inMemOTPs = append(inMemOTPs, otp)
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": fmt.Sprintf("OTP Generated for Session %d (Valid for 7 seconds)", sessionNum),
		"otp":     otp,
	})
}

// Faculty: Get OTPs generated
func GetFacultyOTPs(c *gin.Context) {
	facultyIDStr := c.Query("facultyId")

	if config.DB != nil {
		var otps []models.OTP
		query := config.DB.Order("created_at desc")
		if facultyIDStr != "" {
			fID, _ := strconv.Atoi(facultyIDStr)
			query = query.Where("faculty_id = ?", fID)
		}
		query.Find(&otps)

		// Deactivate expired OTPs (> 7 seconds)
		now := time.Now()
		for i := range otps {
			if otps[i].IsActive && otps[i].ExpiryTime.Before(now) {
				otps[i].IsActive = false
				config.DB.Model(&otps[i]).Update("is_active", false)
			}
		}

		c.JSON(http.StatusOK, otps)
		return
	}

	c.JSON(http.StatusOK, inMemOTPs)
}

// Student: Enter 6-digit OTP to verify attendance (Staff selects session)
func VerifyOTP(c *gin.Context) {
	var req models.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	studentName := req.StudentName
	if studentName == "" {
		studentName = "Student"
	}

	now := time.Now()

	if config.DB != nil {
		// 1. Find matching active OTP that hasn't passed its 7-second expiry
		var otp models.OTP
		err := config.DB.Where("otp_code = ? AND is_active = ? AND expiry_time > ?", req.OTPCode, true, now).First(&otp).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "OTP code has expired (7s limit) or is invalid. Please ask staff to regenerate.",
			})
			return
		}

		// 2. ENFORCE ADMIN FACULTY-STUDENT MAPPING: Check if student is mapped to staff by Admin
		var mappingCount int64
		config.DB.Model(&models.FacultyStudentMapping{}).
			Where("student_id = ? AND faculty_id = ?", req.StudentID, otp.FacultyID).
			Count(&mappingCount)

		if mappingCount == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": fmt.Sprintf("Access Denied: You are NOT mapped to %s by Admin.", otp.FacultyName),
			})
			return
		}

		// 3. Create Attendance Record in MySQL
		attendance := models.OTPMapping{
			OTPID:         otp.ID,
			FacultyID:     otp.FacultyID,
			FacultyName:   otp.FacultyName,
			StudentID:     req.StudentID,
			StudentName:   studentName,
			SessionNumber: otp.SessionNumber,
			CourseCode:    otp.CourseCode,
			CourseName:    otp.CourseName,
			OTPCode:       otp.OTPCode,
			Status:        "VERIFIED",
			CreatedAt:     otp.CreatedAt,
			VerifiedAt:    now,
		}

		if err := config.DB.Create(&attendance).Error; err != nil {
			log.Printf("ERROR: Failed to log attendance in MySQL: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store attendance in database"})
			return
		}
		log.Printf("🔥 SUCCESS: Attendance logged for Student %s in Session %d!\n", studentName, otp.SessionNumber)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": fmt.Sprintf("Attendance Verified for Session %d (%s)!", otp.SessionNumber, otp.CourseCode),
			"mapping": attendance,
		})
		return
	}

	// Fallback logic
	attendance := models.OTPMapping{
		ID:            uint(len(inMemOTPMappings) + 1),
		FacultyID:     2,
		FacultyName:   "Prof. Sarah Jenkins",
		StudentID:     req.StudentID,
		StudentName:   studentName,
		SessionNumber: req.SessionNumber,
		CourseCode:    "CS101",
		CourseName:    "Data Structures",
		OTPCode:       req.OTPCode,
		Status:        "VERIFIED",
		CreatedAt:     now,
		VerifiedAt:    now,
	}
	inMemOTPMappings = append(inMemOTPMappings, attendance)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Attendance Verified!",
		"mapping": attendance,
	})
}

// Student: Get attendance records
func GetStudentOTPs(c *gin.Context) {
	studentIDStr := c.Query("studentId")

	if config.DB != nil {
		var mappings []models.OTPMapping
		query := config.DB.Order("verified_at desc")
		if studentIDStr != "" {
			sID, _ := strconv.Atoi(studentIDStr)
			query = query.Where("student_id = ?", sID)
		}
		query.Find(&mappings)
		c.JSON(http.StatusOK, mappings)
		return
	}

	c.JSON(http.StatusOK, inMemOTPMappings)
}

// Admin: Get all attendance logs
func GetAllOTPMappings(c *gin.Context) {
	if config.DB != nil {
		var mappings []models.OTPMapping
		config.DB.Order("id desc").Find(&mappings)
		c.JSON(http.StatusOK, mappings)
		return
	}

	c.JSON(http.StatusOK, inMemOTPMappings)
}

// Admin: Revoke attendance mapping
func DeleteOTPMapping(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID parameter"})
		return
	}

	if config.DB != nil {
		config.DB.Delete(&models.OTPMapping{}, id)
	} else {
		for i, m := range inMemOTPMappings {
			if m.ID == uint(id) {
				inMemOTPMappings = append(inMemOTPMappings[:i], inMemOTPMappings[i+1:]...)
				break
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Attendance record deleted from database",
	})
}
