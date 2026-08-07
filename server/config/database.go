package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"pcdp-server/models"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func ConnectDatabase() {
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
		&models.OTP{},
		&models.OTPMapping{},
	)
	if err != nil {
		log.Printf("AutoMigrate Error: %v\n", err)
	} else {
		log.Println("🔥 MySQL Tables (`users`, `faculty_student_mappings`, `otps`, `otp_mappings`) migrated successfully!")
	}

	DB = db

	// 4. Seed initial default users & mappings in MySQL
	SeedInitialData()
}

func SeedInitialData() {
	if DB == nil {
		return
	}

	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		log.Println("Seeding 1 Admin, 1 Faculty, and 1 Student into MySQL database `pcdp_app`...")
		users := []models.User{
			{
				Name:       "System Admin",
				Email:      "admin@university.edu",
				Password:   "admin123",
				Role:       "admin",
				Department: "Administration",
				UserCode:   "ADM-001",
			},
			{
				Name:       "Prof. Sarah Jenkins",
				Email:      "sarah.j@university.edu",
				Password:   "faculty123",
				Role:       "faculty",
				Department: "Computer Science",
				UserCode:   "FAC-101",
			},
			{
				Name:       "Alex Johnson",
				Email:      "alex.j@student.edu",
				Password:   "student123",
				Role:       "student",
				Department: "Computer Science",
				UserCode:   "STU-2024-001",
			},
		}

		for _, u := range users {
			res := DB.Create(&u)
			if res.Error != nil {
				log.Printf("Failed to seed user %s: %v\n", u.Email, res.Error)
			}
		}
		log.Println("Seeded default 3 users into MySQL successfully!")
	}
}
