package repositories

import (
	"github.com/google/uuid"
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

type ListRepository interface {
	Create(list *models.List) error
	Update(list *models.List) error
	Delete(id uint) error
	UpdatePosition(boardPublicID string, position []string) error
	GetCardPosition(listPublicID string) ([]uuid.UUID, error)
	FindByBoardID(boardID string) ([]models.List, error)
	FindByPublicID(publicID string) (*models.List, error)
	FindByID(id uint) (*models.List, error)
}

type listrepository struct {
}

func NewListRepository() ListRepository {
	return &listrepository{}
}

func (r *listrepository) Create(list *models.List) error {
	return config.DB.Create(list).Error
}

func (r *listrepository) Update(list *models.List) error {
	return config.DB.Model(&models.List{}).
		Where("public_id = ?", list.PublicID).
		Updates(map[string]interface{}{
			"title": list.Title,
		}).Error
}

func (r *listrepository) Delete(id uint) error {
	return config.DB.Delete(&models.List{}, id).Error
}

func (r *listrepository) UpdatePosition(boardPublicID string, position []string) error {
	return config.DB.Model(&models.ListPosition{}).
		Where("board_internal_id = (SELECT internal_id FROM boards WHERE public_id = ?)", boardPublicID).
		Update("list_order", position).
		Error
}

func (r *listrepository) GetCardPosition(listPublicID string) ([]uuid.UUID, error) {
	var position models.CardPosition
	err := config.DB.Joins("JOIN lists ON list.internal_id = card_positions.list_internal_id").
		Where("list.public_id = ?", listPublicID).Error
	return position.CardOrder, err
}

func (r *listrepository) FindByBoardID(boardID string) ([]models.List, error) {
	var list []models.List
	err := config.DB.Where("board_public_id = ?", boardID).Order("internal_id ASC").Find(&list).Error
	return list, err
}

func (r *listrepository) FindByPublicID(publicID string) (*models.List, error) {
	var list models.List
	err := config.DB.Where("public_id = ?", publicID).First(&list).Error
	return &list, err
}

func (r *listrepository) FindByID(id uint) (*models.List, error) {
	var list models.List
	err := config.DB.First(&list, id).Error
	return &list, err
}
