package service

import (
	"errors"
	"log"

	"github.com/roshith/connectionPooling/internals/database"
	"github.com/roshith/connectionPooling/internals/models"
	"github.com/roshith/connectionPooling/internals/repository"
	"github.com/roshith/connectionPooling/internals/utils"
)

type UserService struct {
	repo *repository.UserRepo
	dbm  *database.Manager
}

func NewUserService(r *repository.UserRepo, dbm *database.Manager) *UserService {
	return &UserService{repo: r, dbm: dbm}
}

func (s *UserService) Register(u *models.User) error {
	db, err := s.dbm.ConnectTenantDB(u.Tenant)
	if err != nil {
		return err
	}

	hash, err := utils.Hash(u.Password)
	if err != nil {
		return err
	}
	u.Password = hash

	return s.repo.Create(db, u)
}
func (s *UserService) Login(tenant, email, pass string) (*models.User, error) {

	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.ByEmail(db, email)
	if err != nil {
		return nil, err
	}

	if !utils.Verify(u.Password, pass) {
		return nil, errors.New("password incurect")
	}
	log.Println("Reset rate limiting for ip and email")
	return u, nil
}

func (s *UserService) GetProfile(tenant string, id uint) (*models.User, error) {
	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return nil, errors.New("tenant code mismatch")
	}
	return s.repo.ByID(db, id)
}

func (s *UserService) UpdateProfile(tenant string, id uint, name, email, pass string) error {
	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return errors.New("tenant code mismatch")
	}

	if pass != "" {
		hash, err := utils.Hash(pass)
		if err != nil {
			return err
		}
		pass = hash
	}

	return s.repo.Update(db, id, name, email, pass)
}

func (s *UserService) DeleteUser(tenant string, id uint) error {
	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return errors.New("tenant code mismatch")
	}
	return s.repo.Delete(db, id)
}

func (s *UserService) AllUsers(tenant string) ([]models.User, error) {
	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return nil, errors.New("tenant code mismatch")
	}
	return s.repo.All(db)
}
func (s *UserService) GetLogerDetails(tenant string, email string) ([]models.TenantLog, error) {
	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return nil, errors.New("tenant code mismatch")
	}
	return s.repo.AllLogs(db, email)
}

func (s *UserService) GetAlllogs(tenant string) ([]models.TenantLog, error) {
	db, err := s.dbm.GetDB(tenant)
	if err != nil {
		return nil, errors.New("tenant code mismatch")
	}
	return s.repo.GetAllLogs(db, tenant)
}
