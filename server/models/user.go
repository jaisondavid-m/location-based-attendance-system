package models

import "time"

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
