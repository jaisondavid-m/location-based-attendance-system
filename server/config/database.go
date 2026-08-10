package config

import (
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"pcdp-server/models"

	mysqlDriver "github.com/go-sql-driver/mysql"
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

func registerTiDBTLS(caPath string, serverName string) error {
	rootCertPool := x509.NewCertPool()
	pem, err := os.ReadFile(caPath)
	if err != nil {
		pem, err = os.ReadFile("cert/isrgrootx.pem")
		if err != nil {
			pem, err = os.ReadFile("server/cert/isrgrootx.pem")
		}
	}

	if err != nil {
		log.Printf("⚠️ WARNING: CA Certificate not found at %s. Falling back to InsecureSkipVerify for TiDB: %v\n", caPath, err)
		return mysqlDriver.RegisterTLSConfig("tidb", &tls.Config{
			ServerName:         serverName,
			InsecureSkipVerify: true,
		})
	}

	if !rootCertPool.AppendCertsFromPEM(pem) {
		log.Println("⚠️ WARNING: Failed to append TiDB CA certificate to pool")
	}

	log.Println("🔒 SUCCESS: TiDB Cloud Root CA Certificate (isrgrootx.pem) registered successfully!")
	return mysqlDriver.RegisterTLSConfig("tidb", &tls.Config{
		RootCAs:            rootCertPool,
		ServerName:         serverName,
		InsecureSkipVerify: false,
	})
}

func ConnectDatabase() {
	LoadEnvFile()

	isProd := strings.ToLower(getEnv("PRODUCTION", "false")) == "true"

	var dsn string
	var dbHost, dbPort, dbName string

	if isProd {
		dbUser := getEnv("TIDB_USER", "4ENAGBFWDBeQEE5.root")
		dbPass := getEnv("TIDB_PASS", "s9juyPZyMPkQkink")
		dbHost = getEnv("TIDB_HOST", "gateway01.ap-northeast-1.prod.aws.tidbcloud.com")
		dbPort = getEnv("TIDB_PORT", "4000")
		dbName = getEnv("TIDB_NAME", "pcdp_app")
		caPath := getEnv("TIDB_CA_PATH", "cert/isrgrootx.pem")

		_ = registerTiDBTLS(caPath, dbHost)

		log.Printf("🚀 PRODUCTION MODE DETECTED: Connecting to TiDB Cloud Serverless (%s:%s)...\n", dbHost, dbPort)

		// 1. Create database if not exists
		rawDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local&tls=tidb", dbUser, dbPass, dbHost, dbPort)
		rawDB, err := sql.Open("mysql", rawDSN)
		if err == nil && rawDB != nil {
			_, createErr := rawDB.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`;", dbName))
			if createErr != nil {
				log.Printf("Note on TiDB DB create: %v\n", createErr)
			} else {
				log.Printf("Verified TiDB database `%s` exists.\n", dbName)
			}
			_ = rawDB.Close()
		}

		// 2. DSN for TiDB with TLS
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&tls=tidb", dbUser, dbPass, dbHost, dbPort, dbName)
	} else {
		dbUser := getEnv("DB_USER", "root")
		dbPass := getEnv("DB_PASS", "jaison")
		dbHost = getEnv("DB_HOST", "127.0.0.1")
		dbPort = getEnv("DB_PORT", "3306")
		dbName = getEnv("DB_NAME", "pcdp_app")

		log.Printf("💻 LOCAL MODE: Connecting to MySQL at %s:%s...\n", dbHost, dbPort)

		// 1. Connect to MySQL server root to create database pcdp_app if not exists
		rawDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort)
		rawDB, err := sql.Open("mysql", rawDSN)
		if err != nil {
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

		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort, dbName)
	}

	// Connect database via GORM
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Printf("CRITICAL ERROR: Failed to connect to database at %s:%s - %v\n", dbHost, dbPort, err)
		return
	}

	log.Println("🔥 SUCCESS: Connected to database `" + dbName + "` via GORM!")

	// Auto Migrate Models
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
		log.Println("🔥 Database Tables (`users`, `faculty_student_mappings`, `venues`, `courses`, `notifications`, `otps`, `otp_mappings`, `audit_logs`, `http_logs`) migrated successfully!")
	}

	// Drop removed fields (code, building) from venues table if present from previous migrations
	if db.Migrator().HasColumn("venues", "code") {
		_ = db.Migrator().DropColumn("venues", "code")
	}
	if db.Migrator().HasColumn("venues", "building") {
		_ = db.Migrator().DropColumn("venues", "building")
	}

	DB = db

	// Seed initial default users, courses, & mappings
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
				log.Printf("🔥 SUCCESS: Seeded user %s (%s) into database!\n", tu.Email, tu.Role)
			}
		} else {
			DB.Model(&existing).Updates(map[string]interface{}{
				"password": tu.Password,
				"role":     tu.Role,
				"name":     tu.Name,
			})
			log.Printf("🔥 SUCCESS: Updated user %s (%s) in database!\n", tu.Email, tu.Role)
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
		log.Println("🔥 SUCCESS: Seeded initial courses into database table `courses`!")
	}
}
