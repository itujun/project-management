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
