package utils

import (
	"time"

	"github.com/roshith/connectionPooling/internals/config"
	"github.com/roshith/connectionPooling/internals/models"
	"gorm.io/gorm"
)

type LoginLimiter struct {
	MaxFail  int
	Duration time.Duration
}

func NewLoginLimiter(cfg *config.AppConfig) *LoginLimiter {
	return &LoginLimiter{
		MaxFail:  cfg.FailedAttempt,
		Duration: time.Duration(cfg.TimeLimit) * time.Minute,
	}
}
func (l *LoginLimiter) IsBlocked(db *gorm.DB, ip, email string) (bool, error) {
	var attempt models.LoginAttempt
	err := db.Where("ip=? AND email=?", ip, email).First(&attempt).Error
	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if time.Since(attempt.FirstFail) > l.Duration {
		return false, nil
	}
	return attempt.Attempts >= l.MaxFail, nil
}
func (l *LoginLimiter) Failed(db *gorm.DB, ip, email string) error {
	var attempt models.LoginAttempt
	now := time.Now()

	err := db.
		Where("ip = ? AND email = ?", ip, email).
		First(&attempt).Error

	if err == gorm.ErrRecordNotFound {
		return db.Create(&models.LoginAttempt{
			IP:        ip,
			Email:     email,
			Attempts:  1,
			FirstFail: now,
			UpdatedAt: now,
		}).Error
	}

	if err != nil {
		return err
	}

	if time.Since(attempt.FirstFail) > l.Duration {
		attempt.Attempts = 1
		attempt.FirstFail = now
		attempt.UpdatedAt = now
		return db.Save(&attempt).Error
	}

	attempt.Attempts++
	attempt.UpdatedAt = now

	return db.Save(&attempt).Error
}

func (l *LoginLimiter) Reset(db *gorm.DB, ip, email string) error {
	return db.
		Where("ip = ? AND email = ?", ip, email).
		Delete(&models.LoginAttempt{}).Error
}
