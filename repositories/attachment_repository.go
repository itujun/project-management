package repositories

import (
	"errors"

	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"gorm.io/gorm"
)

type AttachmentRepository interface {
	FindByPublicID(cardPublicId string) ([]models.CardAttachment, error)
	Create(attachment *models.CardAttachment) error
	DeleteByPublicID(pubId uuid.UUID) error
	GetByPublicID(pubId uuid.UUID) (*models.CardAttachment, error)
}

type attachmentRepository struct {
	db *gorm.DB
}

func NewAttachmentRepository(db *gorm.DB) AttachmentRepository {
	return &attachmentRepository{db}
}

func (r *attachmentRepository) FindByPublicID(cardPublicId string) ([]models.CardAttachment, error) {
	var card models.Card
	// ambil internal id card
	if err := r.db.Where("public_id = ?", cardPublicId).First(&card).Error; err != nil {
		return nil, err
	}

	var attachments []models.CardAttachment
	if err := r.db.Where("card_internal_id = ?", card.InternalID).Find(&attachments).Error; err != nil {
		return nil, err
	}

	return attachments, nil
}

func (r *attachmentRepository) Create(attachment *models.CardAttachment) error {
	return r.db.Create(attachment).Error
}

func (r *attachmentRepository) DeleteByPublicID(pubId uuid.UUID) error {
	return r.db.Where("public_id = ?", pubId).Delete(&models.CardAttachment{}).Error
}

func (r *attachmentRepository) GetByPublicID(pubId uuid.UUID) (*models.CardAttachment, error) {
	var att models.CardAttachment
	if err := r.db.Where("public_id = ?", pubId).First(&att).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &att, nil
}
