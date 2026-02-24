package repository

import (
	"github.com/roshith/connectionPooling/internals/models"
	"gorm.io/gorm"
)

type UserRepo struct{}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (r *UserRepo) Create(db *gorm.DB, u *models.User) error {
	return db.Create(u).Error
}

func (r *UserRepo) ByEmail(db *gorm.DB, email string) (*models.User, error) {
	var u models.User
	if err := db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) ByID(db *gorm.DB, id uint) (*models.User, error) {
	var u models.User
	if err := db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) Update(db *gorm.DB, id uint, name, email, pass string) error {
	return db.Model(&models.User{}).Where("id = ?", id).Updates(models.User{Name: name, Email: email, Password: pass}).Error
}

func (r *UserRepo) Delete(db *gorm.DB, id uint) error {
	return db.Delete(&models.User{}, id).Error
}

func (r *UserRepo) All(db *gorm.DB) ([]models.User, error) {
	var users []models.User
	err := db.Find(&users).Error
	return users, err
}

func (r *UserRepo) AllLogs(db *gorm.DB, email string) ([]models.TenantLog, error) {
	var logs []models.TenantLog

	err := db.Where("email=?", email).Find(&logs).Error
	return logs, err
}

func (r *UserRepo) GetAllLogs(db *gorm.DB, tenannt string) ([]models.TenantLog, error) {
	var logs []models.TenantLog
	err := db.Find(&logs).Error
	return logs, err
}
