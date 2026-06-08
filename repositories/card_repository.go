package repositories

import (
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

type CardRepository interface {
	Create(card *models.Card) error
	Update(card *models.Card) error
	Delete(cardID uint) error
}

type cardRepository struct {
}

func NewCardRepository() CardRepository {
	return &cardRepository{}
}

func (r *cardRepository) Create(card *models.Card) error {
	return config.DB.Create(card).Error
}

func (r *cardRepository) Update(card *models.Card) error {
	return config.DB.Save(card).Error
}

func (r *cardRepository) Delete(cardID uint) error {
	return config.DB.Delete(&models.Card{}, cardID).Error
}
