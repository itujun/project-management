package repositories

import (
	"errors"
	"fmt"

	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
	"gorm.io/gorm"
)

type CardRepository interface {
	Create(card *models.Card) error
	Update(card *models.Card) error
	Delete(cardID uint) error
	FindByID(id uint) (*models.Card, error)
	FindByPublicID(publicID string) (*models.Card, error)
	FindByListID(listID string) ([]models.Card, error)

	FindCardPositionByListID(id int64) (*models.CardPosition, error)
	UpdatePosition(listID string, position []string) error

	GetAssignees(cardID int64) ([]models.CardAssignee, error)

	ReplaceAssignees(
		tx *gorm.DB,
		cardID int64,
		userIDs []int64,
	) error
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

func (r *cardRepository) FindByID(id uint) (*models.Card, error) {
	var card models.Card
	err := config.DB.Preload("Labels").Preload("Assigness").First(&card, id).Error
	return &card, err
}

func (r *cardRepository) FindByPublicID(publicID string) (*models.Card, error) {
	var card models.Card
	if err := config.DB.Preload("Assignees.User", func(tx *gorm.DB) *gorm.DB {
		return tx.Select("internal_id", "public_id", "name", "email")
	}).Preload("Attachments").Where("public_id = ?", publicID).First(&card).Error; err != nil {
		return nil, err
	}

	baseUrl := config.AppConfig.AppUrl

	for i := range card.Attachments {
		card.Attachments[i].FileURL = fmt.Sprintf("%s/files/%s", baseUrl, card.Attachments[i].File)
	}
	return &card, nil
}

func (r *cardRepository) FindByListID(listPublicID string) ([]models.Card, error) {

	var cards []models.Card

	err := config.DB.
		Joins("JOIN lists ON lists.internal_id = cards.list_internal_id").
		Where("lists.public_id = ?", listPublicID).
		Order("position ASC").
		Find(&cards).Error

	return cards, err
}

func (r *cardRepository) FindCardPositionByListID(id int64) (*models.CardPosition, error) {
	var position models.CardPosition

	err := config.DB.
		Where("list_internal_id = ?", id).
		First(&position).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}
	return &position, err
}

func (r *cardRepository) UpdatePosition(listID string, position []string) error {
	return config.DB.Model(&models.CardPosition{}).
		Where("list_internal_id = (SELECT internal_id FROM lists WHERE public_id = ?)", listID).
		Update("card_order", position).Error
}

func (r *cardRepository) GetAssignees(cardID int64) ([]models.CardAssignee, error) {

	var assignees []models.CardAssignee

	err := config.DB.
		Preload("User").
		Where("card_internal_id = ?", cardID).
		Find(&assignees).Error

	return assignees, err
}

func (r *cardRepository) ReplaceAssignees(
	tx *gorm.DB,
	cardID int64,
	userIDs []int64,
) error {

	if err := tx.
		Where("card_internal_id = ?", cardID).
		Delete(&models.CardAssignee{}).Error; err != nil {
		return err
	}

	if len(userIDs) == 0 {
		return nil
	}

	assignees := make([]models.CardAssignee, 0)

	for _, id := range userIDs {

		assignees = append(assignees, models.CardAssignee{
			CardID: cardID,
			UserID: id,
		})
	}

	return tx.Create(&assignees).Error
}
