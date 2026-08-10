package controllers

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

var (
	inMemOTPs        = []models.OTP{}
	inMemOTPMappings = []models.OTPMapping{}
)

func getOTPSecretKey() string {
	if key := os.Getenv("PCDP_SECRET_KEY"); key != "" {
		return key
	}
	return "bitsathy-pcdp-secret-key-2026-master"
}

func deriveOTPKey() []byte {
	sum := sha256.Sum256([]byte(getOTPSecretKey()))
	return sum[:]
}

func encryptOTPValue(plain string) (string, error) {
	block, err := aes.NewCipher(deriveOTPKey())
	if err != nil {
		return "", err
	}

	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(crand.Reader, iv); err != nil {
		return "", err
	}

	padding := aes.BlockSize - (len(plain) % aes.BlockSize)
	if padding == 0 {
		padding = aes.BlockSize
	}
	padded := append([]byte(plain), bytes.Repeat([]byte{byte(padding)}, padding)...)
	cipherText := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(cipherText, padded)

	return "enc:" + base64.StdEncoding.EncodeToString(iv) + ":" + base64.StdEncoding.EncodeToString(cipherText), nil
}

func decryptOTPValue(value string) (string, error) {
	if !strings.HasPrefix(value, "enc:") {
		return value, nil
	}

	parts := strings.SplitN(strings.TrimPrefix(value, "enc:"), ":", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid encrypted otp payload")
	}

	iv, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return "", err
	}
	cipherBytes, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	if len(iv) != aes.BlockSize || len(cipherBytes)%aes.BlockSize != 0 {
		return "", fmt.Errorf("invalid encrypted otp payload")
	}

	block, err := aes.NewCipher(deriveOTPKey())
	if err != nil {
		return "", err
	}

	plain := make([]byte, len(cipherBytes))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, cipherBytes)
	if len(plain) == 0 {
		return "", fmt.Errorf("invalid encrypted otp payload")
	}
	padding := int(plain[len(plain)-1])
	if padding == 0 || padding > len(plain) {
		return "", fmt.Errorf("invalid encrypted otp payload")
	}
	for i := len(plain) - padding; i < len(plain); i++ {
		if int(plain[i]) != padding {
			return "", fmt.Errorf("invalid encrypted otp payload")
		}
	}

	return string(plain[:len(plain)-padding]), nil
}

func isPointInVenue(point models.GeoPoint, corners models.VenueCorners) bool {
	polygon := []models.GeoPoint{
		corners.Corner1,
		corners.Corner2,
		corners.Corner3,
		corners.Corner4,
	}

	x := point.Lat
	y := point.Lng
	inside := false

	for i, j := 0, len(polygon)-1; i < len(polygon); j, i = i, i+1 {
		xi := polygon[i].Lat
		yi := polygon[i].Lng
		xj := polygon[j].Lat
		yj := polygon[j].Lng

		intersect := ((yi > y) != (yj > y)) && (x < (xj-xi)*(y-yi)/(yj-yi)+xi)
		if intersect {
			inside = !inside
		}
	}

	if !inside {
		lats := []float64{corners.Corner1.Lat, corners.Corner2.Lat, corners.Corner3.Lat, corners.Corner4.Lat}
		lngs := []float64{corners.Corner1.Lng, corners.Corner2.Lng, corners.Corner3.Lng, corners.Corner4.Lng}
		buffer25m := 0.000225
		minLat := lats[0]
		maxLat := lats[0]
		minLng := lngs[0]
		maxLng := lngs[0]

		for i := 1; i < len(lats); i++ {
			if lats[i] < minLat {
				minLat = lats[i]
			}
			if lats[i] > maxLat {
				maxLat = lats[i]
			}
			if lngs[i] < minLng {
				minLng = lngs[i]
			}
			if lngs[i] > maxLng {
				maxLng = lngs[i]
			}
		}

		minLat -= buffer25m
		maxLat += buffer25m
		minLng -= buffer25m
		maxLng += buffer25m

		if x >= minLat && x <= maxLat && y >= minLng && y <= maxLng {
			inside = true
		}
	}

	return inside
}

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
		LogAudit(c, "OTP_GENERATED", "faculty", otp.FacultyName, otp.FacultyID, "SUCCESS", fmt.Sprintf("Generated 7s OTP %s for %s Session %d", otp.OTPCode, otp.CourseCode, otp.SessionNumber))
		log.Printf("🔥 SUCCESS: Generated 7-second OTP %s (Session %d) stored in MySQL!\n", otp.OTPCode, otp.SessionNumber)
	} else {
		otp.ID = uint(len(inMemOTPs) + 1)
		inMemOTPs = append(inMemOTPs, otp)
	}

	responseOTP := otp
	if encryptedOTP, err := encryptOTPValue(otp.OTPCode); err == nil {
		responseOTP.OTPCode = encryptedOTP
	} else {
		log.Printf("WARN: Failed to encrypt OTP for response: %v\n", err)
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": fmt.Sprintf("OTP Generated for Session %d (Valid for 7 seconds)", sessionNum),
		"otp":     responseOTP,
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
	if config.DB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Database connection is required for verification"})
		return
	}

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
		incomingOTP, err := decryptOTPValue(req.OTPCode)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid OTP payload. Please regenerate and try again.",
			})
			return
		}

		log.Printf("🔐 OTP DECRYPTED (Key: %s): %s -> %s\n", getOTPSecretKey(), req.OTPCode, incomingOTP)

		var otp models.OTP
		err = config.DB.Where("otp_code = ? AND is_active = ? AND expiry_time > ?", incomingOTP, true, now).First(&otp).Error
		if err != nil {
			LogAudit(c, "OTP_VERIFY_FAILED", "student", studentName, req.StudentID, "FAILED", "OTP code expired (7s limit) or invalid")
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "OTP code has expired (7s limit) or is invalid. Please ask staff to regenerate.",
			})
			return
		}

		// 2. ENFORCE ADMIN FACULTY-STUDENT MAPPING: Check if student is mapped to staff by Admin
		var mappingCount int64
		var mapping models.FacultyStudentMapping
		if err := config.DB.Where("student_id = ? AND faculty_id = ?", req.StudentID, otp.FacultyID).First(&mapping).Error; err != nil {
			LogAudit(c, "OTP_VERIFY_FAILED", "student", studentName, req.StudentID, "FAILED", fmt.Sprintf("Student not mapped to faculty %s", otp.FacultyName))
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": fmt.Sprintf("Access Denied: You are NOT mapped to %s by Admin.", otp.FacultyName),
			})
			return
		}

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

		if req.StudentLocation == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Student GPS location is required for venue verification.",
			})
			return
		}

		if mapping.VenueID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "No venue is mapped to this student. Ask Admin to assign a venue first.",
			})
			return
		}

		var venue models.Venue
		if err := config.DB.First(&venue, mapping.VenueID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Mapped venue not found in database. Please contact Admin.",
			})
			return
		}

		if !isPointInVenue(*req.StudentLocation, venue.Corners) {
			LogAudit(c, "OTP_VERIFY_FAILED", "student", studentName, req.StudentID, "FAILED", fmt.Sprintf("Geofence Violation: Outside venue %s", venue.Name))
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": fmt.Sprintf("Geofence Violation: You are outside the assigned venue \"%s\".", venue.Name),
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
			OTPCode:       incomingOTP,
			VenueID:       venue.ID,
			VenueName:     venue.Name,
			Status:        "VERIFIED",
			CreatedAt:     otp.CreatedAt,
			VerifiedAt:    now,
		}

		if err := config.DB.Create(&attendance).Error; err != nil {
			log.Printf("ERROR: Failed to log attendance in MySQL: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store attendance in database"})
			return
		}
		LogAudit(c, "OTP_VERIFIED", "student", studentName, req.StudentID, "SUCCESS", fmt.Sprintf("Attendance verified for Session %d (%s) inside venue %s", otp.SessionNumber, otp.CourseCode, venue.Name))
		log.Printf("🔥 SUCCESS: Attendance logged for Student %s in Session %d!\n", studentName, otp.SessionNumber)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": fmt.Sprintf("Attendance Verified for Session %d (%s)!", otp.SessionNumber, otp.CourseCode),
			"mapping": attendance,
		})
		return
	}

	c.JSON(http.StatusServiceUnavailable, gin.H{
		"success": false,
		"message": "Database connection is required for verification.",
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
