package models

import "time"

type LoginAttempt struct {
	ID        uint   `gorm:"primaryKey"`
	IP        string `gorm:"not null"`
	Email     string `gorm:"not null"`
	Attempts  int
	FirstFail time.Time
	UpdatedAt time.Time
}
