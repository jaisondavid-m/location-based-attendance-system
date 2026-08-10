package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"pcdp-server/models"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func LoadEnvFile() {
	buf, err := os.ReadFile(".env")
	if err != nil {
		buf, err = os.ReadFile("../.env")
	}
	if err == nil {
		lines := strings.Split(string(buf), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				val = strings.Trim(val, `"'`)
				if os.Getenv(key) == "" {
					_ = os.Setenv(key, val)
				}
			}
		}
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func ConnectDatabase() {
	LoadEnvFile()
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASS", "jaison")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "pcdp_app")

	// 1. Connect to MySQL server root to create database pcdp_app if not exists
	rawDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort)
	rawDB, err := sql.Open("mysql", rawDSN)
	if err != nil {
		// Fallback to localhost if 127.0.0.1 failed
		dbHost = "localhost"
		rawDSN = fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort)
		rawDB, err = sql.Open("mysql", rawDSN)
	}

	if err == nil && rawDB != nil {
		_, createErr := rawDB.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`;", dbName))
		if createErr != nil {
			log.Printf("Create DB error: %v\n", createErr)
		} else {
			log.Printf("Verified MySQL database `%s` exists.\n", dbName)
		}
		_ = rawDB.Close()
	}

	// 2. Connect to pcdp_app database via GORM
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort, dbName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Log SQL queries for debugging
	})

	if err != nil {
		log.Printf("CRITICAL ERROR: Failed to connect to MySQL database at %s:%s - %v\n", dbHost, dbPort, err)
		log.Println("Please verify MySQL is running on port 3306 with password 'jaison'")
		return
	}

	log.Println("🔥 SUCCESS: Connected to MySQL database `" + dbName + "` via GORM!")

	// 3. Auto Migrate Models in MySQL
	err = db.AutoMigrate(
		&models.User{},
		&models.FacultyStudentMapping{},
		&models.Venue{},
		&models.Course{},
		&models.Notification{},
		&models.OTP{},
		&models.OTPMapping{},
		&models.AuditLog{},
		&models.HTTPLog{},
	)
	if err != nil {
		log.Printf("AutoMigrate Error: %v\n", err)
	} else {
		log.Println("🔥 MySQL Tables (`users`, `faculty_student_mappings`, `venues`, `courses`, `notifications`, `otps`, `otp_mappings`, `audit_logs`, `http_logs`) migrated successfully!")
	}

	// Drop removed fields (code, building) from venues table if present from previous migrations
	if db.Migrator().HasColumn("venues", "code") {
		_ = db.Migrator().DropColumn("venues", "code")
	}
	if db.Migrator().HasColumn("venues", "building") {
		_ = db.Migrator().DropColumn("venues", "building")
	}

	DB = db

	// 4. Seed initial default users & mappings in MySQL
	SeedInitialData()
}

func SeedInitialData() {
	if DB == nil {
		return
	}

	targetUsers := []models.User{
		{
			Name:       "System Admin",
			Email:      "admin@bitsathy.ac.in",
			Password:   "password",
			Role:       "admin",
			Department: "Administration",
			UserCode:   "ADM-001",
		},
		{
			Name:       "Dr. Ashokan",
			Email:      "ashokan@bitsathy.ac.in",
			Password:   "password",
			Role:       "faculty",
			Department: "Computer Science",
			UserCode:   "FAC-101",
		},
		{
			Name:       "Jaison David M",
			Email:      "jaisondavidm.cs25@bitsathy.ac.in",
			Password:   "password",
			Role:       "student",
			Department: "Computer Science",
			UserCode:   "STU-2024-001",
		},
	}

	// Remove any old non-matching dummy users
	DB.Where("email NOT IN ?", []string{
		"admin@bitsathy.ac.in",
		"ashokan@bitsathy.ac.in",
		"jaisondavidm.cs25@bitsathy.ac.in",
	}).Delete(&models.User{})

	for _, tu := range targetUsers {
		var existing models.User
		err := DB.Where("email = ?", tu.Email).First(&existing).Error
		if err != nil {
			if createErr := DB.Create(&tu).Error; createErr != nil {
				log.Printf("Failed to seed user %s: %v\n", tu.Email, createErr)
			} else {
				log.Printf("🔥 SUCCESS: Seeded user %s (%s) into MySQL!\n", tu.Email, tu.Role)
			}
		} else {
			DB.Model(&existing).Updates(map[string]interface{}{
				"password": tu.Password,
				"role":     tu.Role,
				"name":     tu.Name,
			})
			log.Printf("🔥 SUCCESS: Updated user %s (%s) in MySQL!\n", tu.Email, tu.Role)
		}
	}

	// Seed initial courses if courses table is empty
	var courseCount int64
	DB.Model(&models.Course{}).Count(&courseCount)
	if courseCount == 0 {
		initialCourses := []models.Course{
			{CourseCode: "CS101", CourseName: "Data Structures & Algorithms", Department: "Computer Science"},
			{CourseCode: "CS102", CourseName: "Database Management Systems", Department: "Computer Science"},
			{CourseCode: "CS103", CourseName: "Web Technology & Geofencing", Department: "Computer Science"},
			{CourseCode: "EC201", CourseName: "Digital Signal Processing", Department: "Electronics"},
		}
		for _, c := range initialCourses {
			_ = DB.Create(&c)
		}
		log.Println("🔥 SUCCESS: Seeded initial courses into MySQL table `courses`!")
	}
}
