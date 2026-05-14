package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/repositories"
)

type BoardService interface {
	CreateBoard(board *models.Board) error
	UpdateBoard(board *models.Board) error
	GetBoardByPublicID(id string) (*models.Board, error)
	AddMembers(boardPublicID string, userPublicIDs []string) error
}

type boardservice struct {
	boardRepo       repositories.BoardRepository
	userRepo        repositories.UserRepository
	boardMemberRepo repositories.BoardMemberRepository
}

func NewBoardService(boardRepo repositories.BoardRepository, userRepo repositories.UserRepository, boardMemberRepo repositories.BoardMemberRepository) BoardService {
	return &boardservice{boardRepo, userRepo, boardMemberRepo}
}

func (s *boardservice) CreateBoard(board *models.Board) error {
	user, err := s.userRepo.FindByPublicID(board.OwnerPublicID.String())
	if err != nil {
		return errors.New("owner not found")
	}
	board.PublicID = uuid.New()
	board.OwnerID = user.InternalID

	return s.boardRepo.Create(board)
}

func (s *boardservice) UpdateBoard(board *models.Board) error {
	return s.boardRepo.Update(board)
}
func (s *boardservice) GetBoardByPublicID(id string) (*models.Board, error) {
	return s.boardRepo.FindByPublicID(id)
}

func (s *boardservice) AddMembers(boardPublicID string, userPublicIDs []string) error {
	board, err := s.boardRepo.FindByPublicID(boardPublicID)
	if err != nil {
		return errors.New("board not found")
	}

	var userInternalIDs []uint
	for _, userPublicID := range userPublicIDs {
		user, err := s.userRepo.FindByPublicID(userPublicID)
		if err != nil {
			return errors.New("user not found: " + userPublicID)
		}
		userInternalIDs = append(userInternalIDs, uint(user.InternalID))
	}

	// cek keanggotaan
	existingMembers, err := s.boardMemberRepo.GetMembers(board.PublicID.String())
	if err != nil {
		return err
	}

	// cek cepat menggunakan map
	memberMap := make(map[uint]bool)
	for _, member := range existingMembers {
		memberMap[uint(member.InternalID)] = true // hasilnya= memberMap[1] = true
	}

	var newMemberIDs []uint
	for _, userID := range userInternalIDs {
		if !memberMap[userID] {
			// user belum menjadi member? tambahkan
			newMemberIDs = append(newMemberIDs, userID)
		}
	}
	if len(newMemberIDs) == 0 {
		return nil
	}
	return s.boardRepo.AddMember(uint(board.InternalID), newMemberIDs)
}
