package models

import (
	"time"
)

type User struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name       string    `json:"name"`
	Email      string    `gorm:"type:varchar(191);uniqueIndex" json:"email"`
	Password   string    `json:"password,omitempty"`
	Role       string    `json:"role"` 
	Department string    `json:"department"`
	UserCode   string    `json:"userCode"`
	CreatedAt  time.Time `json:"createdAt"`
}

type FacultyStudentMapping struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	FacultyID   uint      `json:"facultyId"`
	FacultyName string    `json:"facultyName"`
	StudentID   uint      `json:"studentId"`
	StudentName string    `json:"studentName"`
	SubjectName string    `json:"subjectName"`
	CreatedAt   time.Time `json:"createdAt"`
}

type OTP struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	FacultyID     uint      `json:"facultyId"`
	FacultyName   string    `json:"facultyName"`
	SessionNumber int       `json:"sessionNumber"` // 1 to 7
	CourseCode    string    `json:"courseCode"`
	CourseName    string    `json:"courseName"`
	OTPCode       string    `json:"otpCode"`
	ExpiryTime    time.Time `json:"expiryTime"`
	IsActive      bool      `json:"isActive"`
	CreatedAt     time.Time `json:"createdAt"`
}

type OTPMapping struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	OTPID         uint      `json:"otpId"`
	FacultyID     uint      `json:"facultyId"`
	FacultyName   string    `json:"facultyName"`
	StudentID     uint      `json:"studentId"`
	StudentName   string    `json:"studentName"`
	SessionNumber int       `json:"sessionNumber"` // 1 to 7
	CourseCode    string    `json:"courseCode"`
	CourseName    string    `json:"courseName"`
	OTPCode       string    `json:"otpCode"`
	Status        string    `json:"status"` // "VERIFIED", "EXPIRED", "PENDING"
	CreatedAt     time.Time `json:"createdAt"`
	VerifiedAt    time.Time `json:"verifiedAt"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	User    *User  `json:"user,omitempty"`
}

type CreateUserRequest struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Role       string `json:"role"` // "faculty" or "student"
	Department string `json:"department"`
	UserCode   string `json:"userCode"`
}

type CreateFacultyStudentMappingRequest struct {
	FacultyID   uint   `json:"facultyId"`
	FacultyName string `json:"facultyName"`
	StudentID   uint   `json:"studentId"`
	StudentName string `json:"studentName"`
	SubjectName string `json:"subjectName"`
}

type GenerateOTPRequest struct {
	FacultyID       uint   `json:"facultyId"`
	FacultyName     string `json:"facultyName"`
	SessionNumber   int    `json:"sessionNumber"` // 1 to 7
	CourseCode      string `json:"courseCode"`
	CourseName      string `json:"courseName"`
	DurationMinutes int    `json:"durationMinutes"`
}

type VerifyOTPRequest struct {
	StudentID     uint   `json:"studentId"`
	StudentName   string `json:"studentName"`
	SessionNumber int    `json:"sessionNumber"`
	OTPCode       string `json:"otpCode"`
}
