package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/repositories"
)

type AttachmentService interface {
	Create(cardPublicId, userPublicId, filename string) (*models.CardAttachment, error)
	DeleteByPublicID(pubId uuid.UUID) error
}

type attachmentService struct {
	attachmentRepo repositories.AttachmentRepository
	cardRepo       repositories.CardRepository
	userRepo       repositories.UserRepository
}

func NewAttachmentService(
	attachmentRepo repositories.AttachmentRepository,
	cardRepo repositories.CardRepository,
	userRepo repositories.UserRepository,
) AttachmentService {
	return &attachmentService{attachmentRepo, cardRepo, userRepo}
}

func (s *attachmentService) GetByPublicID(pubID uuid.UUID) (*models.CardAttachment, error) {
	return s.attachmentRepo.GetByPublicID(pubID)
}

func (s *attachmentService) Create(cardPublicId, userPublicId, filename string) (*models.CardAttachment, error) {
	// cek ketersediaan card
	card, err := s.cardRepo.FindByPublicID(cardPublicId)
	if err != nil {
		return nil, errors.New("card not found")
	}
	// cek ketersediaan user
	user, err := s.userRepo.FindByPublicID(userPublicId)
	if err != nil {
		return nil, errors.New("user not found")
	}
	// buat objek attachment
	attach := &models.CardAttachment{
		PublicID:  uuid.New(),
		CardID:    card.InternalID,
		UserID:    user.InternalID,
		File:      filename,
		CreatedAt: time.Now(),
	}
	if err := s.attachmentRepo.Create(attach); err != nil {
		return nil, err
	}
	return attach, nil
}

func (s *attachmentService) DeleteByPublicID(pubId uuid.UUID) error {
	return s.attachmentRepo.DeleteByPublicID(pubId)
}
