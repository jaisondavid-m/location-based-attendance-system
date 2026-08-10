package models

import "time"

type Course struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseCode string    `gorm:"size:50;not null;uniqueIndex" json:"courseCode"`
	CourseName string    `gorm:"size:255;not null" json:"courseName"`
	Department string    `gorm:"size:100;default:'Computer Science'" json:"department"`
	CreatedAt  time.Time `json:"createdAt"`
}
