package models

import "time"

type HTTPLog struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Method       string    `gorm:"size:10;index" json:"method"`
	Endpoint     string    `gorm:"size:255;index" json:"endpoint"`
	StatusCode   int       `gorm:"index" json:"statusCode"`
	StatusText   string    `json:"statusText"`
	DurationMs   int64     `json:"durationMs"`
	IPAddress    string    `json:"ipAddress"`
	RequestBody  string    `gorm:"type:text" json:"requestBody"`
	ResponseBody string    `gorm:"type:text" json:"responseBody"`
	CreatedAt    time.Time `gorm:"index" json:"createdAt"`
}
