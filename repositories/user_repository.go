package repositories

import (
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

// Interface UserRepository
type UserRepository interface {
	CreateUser(user *models.User) error
	FindUserByEmail(email string) (*models.User, error)
	FindByID(id uint) (*models.User, error)
	FindByPublicID(publicId string) (*models.User, error)
}

// Implementasi UserRepository
type userRepository struct {
	//
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) CreateUser(user *models.User) error {
	return config.DB.Create(user).Error
}

func (r *userRepository) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := config.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := config.DB.First(&user, id).Error
	return &user, err
}
func (r *userRepository) FindByPublicID(publicId string) (*models.User, error) {
	var user models.User
	err := config.DB.Where("public_id = ?", publicId).First(&user).Error
	return &user, err
}
