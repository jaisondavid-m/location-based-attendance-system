package models

import "time"

type FacultyStudentMapping struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	FacultyID   uint      `json:"facultyId"`
	FacultyName string    `json:"facultyName"`
	StudentID   uint      `json:"studentId"`
	StudentName string    `json:"studentName"`
	SubjectName string    `json:"subjectName"`
	VenueID     uint      `json:"venueId"`
	VenueName   string    `json:"venueName"`
	CreatedAt   time.Time `json:"createdAt"`
}

type CreateFacultyStudentMappingRequest struct {
	FacultyID   uint   `json:"facultyId"`
	FacultyName string `json:"facultyName"`
	StudentID   uint   `json:"studentId"`
	StudentName string `json:"studentName"`
	SubjectName string `json:"subjectName"`
	VenueID     uint   `json:"venueId"`
	VenueName   string `json:"venueName"`
}
