package models

import "time"

// TenantLog stores per-request info for a tenant
type TenantLog struct {
	ID         uint      `gorm:"primaryKey"`
	Email      string    `gorm:"not null"`
	Route      string    `gorm:"not null"`
	Method     string    `gorm:"not null"`
	StatusCode int       `gorm:"not null"`
	UserAgent  string    `gorm:"not null"`
	IP         string    `gorm:"not null"`
	Duration   int64     `gorm:"not null"`
	Data       string    `gorm:"type:text"`
	StartedAt  time.Time `gorm:"not null"`
	CreatedAt  time.Time `gorm:"not null"`
}
