package repositories

import (
	"strings"

	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

// Interface UserRepository
type UserRepository interface {
	CreateUser(user *models.User) error
	FindUserByEmail(email string) (*models.User, error)
	FindByID(id uint) (*models.User, error)
	FindByPublicID(publicId string) (*models.User, error)
	FindAllPagination(filter, sort string, limit, ofset int) ([]models.User, int64, error)
	Update(user *models.User) error
	Delete(id uint) error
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

func (r *userRepository) FindAllPagination(filter, sort string, limit, ofset int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	db := config.DB.Model(&models.User{})

	// filtering
	if filter != "" {
		filterPattern := "%" + filter + "%"
		db = db.Where("name ilike ? OR email ilike ?", filterPattern, filterPattern)
	}

	// count total data
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// sorting
	if sort != "" {
		// Misalnya sort = name, maka (ASC ascending),
		// sort = -name, maka (DESC descending)
		if sort == "-id" {
			sort = "-internal_id"
		} else {
			sort = "internal_id"
		}

		if strings.HasPrefix(sort, "-") {
			sort = strings.TrimPrefix(sort, "-") + " DESC"
		} else {
			sort += " ASC"
		}

		db = db.Order(sort)
	}

	err := db.Limit(limit).Offset(ofset).Find(&users).Error
	return users, total, err
}

func (r *userRepository) Update(user *models.User) error {
	return config.DB.Model(&models.User{}).
		Where("public_id = ?", user.PublicID).Updates(map[string]interface{}{
		"name": user.Name,
	}).Error
}

func (r *userRepository) Delete(id uint) error {
	return config.DB.Delete(&models.User{}, id).Error
}
