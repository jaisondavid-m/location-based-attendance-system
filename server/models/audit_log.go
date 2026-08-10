package models

import "time"

type AuditLog struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Action    string    `gorm:"index" json:"action"`
	Role      string    `json:"role"`
	ActorName string    `json:"actorName"`
	ActorID   uint      `json:"actorId"`
	Details   string    `gorm:"type:text" json:"details"`
	Status    string    `json:"status"` // "SUCCESS", "FAILED", "INFO", "WARNING"
	IPAddress string    `json:"ipAddress"`
	CreatedAt time.Time `gorm:"index" json:"createdAt"`
}
