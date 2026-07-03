package services

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/models/types"
	"github.com/itujun/project-management/repositories"
	"gorm.io/gorm"
)

type CardService interface {
	Create(card *models.Card, listPublicID string) error
	Update(card *models.Card, listPublicID string) error
	Delete(id uint) error

	GetByListID(listPublicID string) ([]models.Card, error)
	GetByID(id uint) (*models.Card, error)
	GetByPublicID(publicID string) (*models.Card, error)

	UpdateAssignees(
		cardPublicID string,
		userPublicIDs []string,
	) error

	GetAssignees(
		cardPublicID string,
	) ([]models.CardAssignee, error)
}

type cardService struct {
	cardRepo repositories.CardRepository
	listRepo repositories.ListRepository
	userRepo repositories.UserRepository
}

func NewCardService(cardRepo repositories.CardRepository, listRepo repositories.ListRepository, userRepo repositories.UserRepository) CardService {
	return &cardService{
		cardRepo: cardRepo,
		listRepo: listRepo,
		userRepo: userRepo,
	}
}

func (s *cardService) Create(card *models.Card, listPublicID string) error {
	// 1. Ambil list dari listPublicID
	list, err := s.listRepo.FindByPublicID(listPublicID)
	if err != nil {
		return fmt.Errorf("list not found: %w", err)
	}

	// 2. Set list_internal_id
	card.ListID = list.InternalID

	// 3. Generate public_id jika belum ada
	if card.PublicID == uuid.Nil {
		card.PublicID = uuid.New()
	}
	card.CreatedAt = time.Now()

	// 4. mulai transaksi
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// 5. Simpan card
	if err := tx.Create(card).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create card: %w", err)
	}

	//  6. Update atau buat card_position
	var position models.CardPosition
	if err := tx.Model(&models.CardPosition{}).
		Where("list_internal_id = ?", list.InternalID).
		First(&position).Error; err != nil {
		// Jika tidak ditemukan, buat baru
		position = models.CardPosition{
			PublicID:  uuid.New(),
			ListID:    list.InternalID,
			CardOrder: types.UUIDArray{card.PublicID},
		}
		if err := tx.Create(&position).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to create card position: %w", err)
		}
	} else {
		// tambahkan card baru ke urutan
		position.CardOrder = append(position.CardOrder, card.PublicID)
		if err := tx.Model(&models.CardPosition{}).
			Where("internal_id = ?", position.InternalID).
			Update("card_order", position.CardOrder).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to update card position: %w", err)
		}
	}

	// 7. Commit transaksi
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *cardService) Update(card *models.Card, listPublicID string) error {
	// ambil card lama
	existingCard, err := s.cardRepo.FindByPublicID(card.PublicID.String())
	if err != nil {
		return fmt.Errorf("card not found: %w", err)
	}

	// ambil list baru
	newList, err := s.listRepo.FindByPublicID(listPublicID)
	if err != nil {
		return fmt.Errorf("list not found: %w", err)
	}

	// mulai transaksi
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// jika pindah list, maka hapus dari posisi lama, lalu tambahkan ke list baru
	if existingCard.ListID != newList.InternalID {
		// hapus dari posisi lama
		var oldPosition models.CardPosition
		if err := tx.Where("list_internal_id = ?", existingCard.ListID).
			First(&oldPosition).Error; err != nil {
			filtered := make(types.UUIDArray, 0, len(oldPosition.CardOrder))
			for _, id := range oldPosition.CardOrder {
				if id != existingCard.PublicID {
					filtered = append(filtered, id)
				}
			}
			// update
			if err := tx.Model(&models.CardPosition{}).
				Where("internal_id = ?", oldPosition.InternalID).
				Update("card_order", types.UUIDArray(filtered)).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to update old card position: %w", err)
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return fmt.Errorf("failed to find old card position: %w", err)
		}
		// tambah ke list baru
		var newPosition models.CardPosition
		res := tx.Where("list_internal_id = ?", newList.InternalID).
			First(&newPosition)
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			// buat baru jika belum ada
			newPosition = models.CardPosition{
				PublicID:  uuid.New(),
				ListID:    newList.InternalID,
				CardOrder: types.UUIDArray{existingCard.PublicID},
			}
			if err := tx.Create(&newPosition).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to create new card position: %w", err)
			}
		} else if res.Error == nil {
			// update/tambahkan jika sudah ada
			updateOrder := append(newPosition.CardOrder, existingCard.PublicID)
			if err := tx.Model(&models.CardPosition{}).
				Where("internal_id = ?", newPosition.InternalID).
				Update("card_order", types.UUIDArray(updateOrder)).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to update new card position: %w", err)
			}
		} else {
			tx.Rollback()
			return fmt.Errorf("failed to find new card position: %w", err)
		}
	}

	// update data card
	card.InternalID = existingCard.InternalID
	card.PublicID = existingCard.PublicID
	card.ListID = newList.InternalID

	if err := tx.Save(card).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update card: %w", err)
	}

	// commit transaksi
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *cardService) Delete(id uint) error {
	return s.cardRepo.Delete(id)
}

func (s *cardService) GetByListID(listPublicID string) ([]models.Card, error) {
	// verifikasi list tersedia
	list, err := s.listRepo.FindByPublicID(listPublicID)
	if err != nil {
		return nil, fmt.Errorf("list not found: %w", err)
	}

	// ambil card position
	position, err := s.cardRepo.FindCardPositionByListID(list.InternalID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			position = nil
		} else {
			return nil, fmt.Errorf("failed to find card position: %w", err)
		}
	}

	// ambil semua card di list tersebut
	cards, err := s.cardRepo.FindByListID(listPublicID)
	if err != nil {
		return nil, fmt.Errorf("failed to find cards by list ID: %w", err)
	}

	// urutkan card berdasarkan posisi / sorting
	if position != nil && len(position.CardOrder) > 0 {
		cards = sortCardByPosition(cards, position.CardOrder)
	}
	return cards, nil
}

func sortCardByPosition(cards []models.Card, order []uuid.UUID) []models.Card {
	// buat map untuk perncarian cepat
	orderMap := make(map[uuid.UUID]int)
	for i, id := range order {
		orderMap[id] = i
	}

	defaultIndex := len(order)

	// sorting slice
	sort.SliceStable(cards, func(i, j int) bool {
		idxI, okI := orderMap[cards[i].PublicID]
		if !okI {
			idxI = defaultIndex
		}

		idxJ, okJ := orderMap[cards[j].PublicID]
		if !okJ {
			idxJ = defaultIndex
		}

		if idxI == idxJ {
			return cards[i].CreatedAt.Before(cards[j].CreatedAt)
		}

		return idxI < idxJ
	})
	return cards
}

func (s *cardService) GetByID(id uint) (*models.Card, error) {
	return s.cardRepo.FindByID(id)
}

func (s *cardService) GetByPublicID(publicID string) (*models.Card, error) {
	return s.cardRepo.FindByPublicID(publicID)
}

func (s *cardService) UpdateAssignees(
	cardPublicID string,
	userPublicIDs []string,
) error {

	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return err
	}

	userIDs := []int64{}

	for _, id := range userPublicIDs {

		user, err := s.userRepo.FindByPublicID(id)
		if err != nil {
			return err
		}

		userIDs = append(userIDs, user.InternalID)
	}

	tx := config.DB.Begin()

	if err := s.cardRepo.ReplaceAssignees(
		tx,
		card.InternalID,
		userIDs,
	); err != nil {

		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *cardService) GetAssignees(
	cardPublicID string,
) ([]models.CardAssignee, error) {

	card, err := s.cardRepo.FindByPublicID(cardPublicID)
	if err != nil {
		return nil, err
	}

	return s.cardRepo.GetAssignees(card.InternalID)
}
