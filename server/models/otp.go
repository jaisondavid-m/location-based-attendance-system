package models

import "time"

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
	VenueID       uint      `json:"venueId"`
	VenueName     string    `json:"venueName"`
	Status        string    `json:"status"` // "VERIFIED", "EXPIRED", "PENDING"
	CreatedAt     time.Time `json:"createdAt"`
	VerifiedAt    time.Time `json:"verifiedAt"`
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
	StudentID       uint      `json:"studentId"`
	StudentName     string    `json:"studentName"`
	SessionNumber   int       `json:"sessionNumber"`
	OTPCode         string    `json:"otpCode"`
	StudentLocation *GeoPoint `json:"studentLocation,omitempty"`
}
