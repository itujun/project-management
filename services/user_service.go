package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/repositories"
	"github.com/itujun/project-management/utils"
)

type UserService interface {
	RegisterUser(user *models.User) error
	LoginUser(email, password string) (*models.User, error)
	GetByID(id uint) (*models.User, error)
	GetByPublicID(publicId string) (*models.User, error)
	GetAllPagination(filter, sort string, limit, ofset int) ([]models.User, int64, error)
	UpdateUser(user *models.User) error
	DeleteUser(id uint) error
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
	// return &userService{repo} // bisa juga seperti ini, karena field repo hanya ada satu, jadi bisa langsung diisi dengan repo tanpa menyebutkan nama fieldnya
}

func (s *userService) RegisterUser(user *models.User) error {
	// cek apakah email sudah terdaftar
	existingUser, _ := s.repo.FindUserByEmail(user.Email)
	if existingUser.InternalID != 0 {
		return errors.New("email already registered")
	}

	// hash password
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	// set hashed password ke user
	user.Password = hashedPassword

	// set role
	user.Role = "user"

	// set public id
	user.PublicID = uuid.New()

	// create user
	return s.repo.CreateUser(user)
}

func (s *userService) LoginUser(email, password string) (*models.User, error) {
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return nil, errors.New("invalid credential")
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, errors.New("invalid credential")
	}

	return user, nil
}

func (s *userService) GetByID(id uint) (*models.User, error) {
	return s.repo.FindByID(id)
}
func (s *userService) GetByPublicID(publicId string) (*models.User, error) {
	return s.repo.FindByPublicID(publicId)
}

func (s *userService) GetAllPagination(filter, sort string, limit, ofset int) ([]models.User, int64, error) {
	return s.repo.FindAllPagination(filter, sort, limit, ofset)
}

func (s *userService) UpdateUser(user *models.User) error {
	return s.repo.Update(user)
}

func (s *userService) DeleteUser(id uint) error {
	return s.repo.Delete(id)
}
