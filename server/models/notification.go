package models

import "time"

type Notification struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title         string    `gorm:"size:255;not null" json:"title"`
	Message       string    `gorm:"type:text;not null" json:"message"`
	SenderRole    string    `gorm:"size:50;default:'admin'" json:"senderRole"`
	SenderName    string    `gorm:"size:100;default:'System Admin'" json:"senderName"`
	RecipientType string    `gorm:"size:50;default:'BROADCAST'" json:"recipientType"` // "BROADCAST" or "SPECIFIC"
	RecipientID   uint      `gorm:"index;default:0" json:"recipientId"`
	RecipientName string    `gorm:"size:100;default:'All Users'" json:"recipientName"`
	IsRead        bool      `gorm:"default:false" json:"isRead"`
	CreatedAt     time.Time `gorm:"index" json:"createdAt"`
}
