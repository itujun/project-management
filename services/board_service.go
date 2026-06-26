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
	GetMembers(boardPublicID string) ([]models.User, error)
	RemoveMembers(boardPublicID string, userPublicIDs []string) error
	GetAllByUserPaginate(userID, filter, sort string, limit, offset int) ([]models.Board, int64, error)
	GetAllPaginate(filter, sort string, limit, offset int) ([]models.Board, int64, error)
}

type boardService struct {
	boardRepo       repositories.BoardRepository
	userRepo        repositories.UserRepository
	boardMemberRepo repositories.BoardMemberRepository
}

func NewBoardService(boardRepo repositories.BoardRepository, userRepo repositories.UserRepository, boardMemberRepo repositories.BoardMemberRepository) BoardService {
	return &boardService{boardRepo, userRepo, boardMemberRepo}
}

func (s *boardService) CreateBoard(board *models.Board) error {
	user, err := s.userRepo.FindByPublicID(board.OwnerPublicID.String())
	if err != nil {
		return errors.New("owner not found")
	}
	board.PublicID = uuid.New()
	board.OwnerID = user.InternalID

	return s.boardRepo.Create(board)
}

func (s *boardService) UpdateBoard(board *models.Board) error {
	return s.boardRepo.Update(board)
}
func (s *boardService) GetBoardByPublicID(id string) (*models.Board, error) {
	return s.boardRepo.FindByPublicID(id)
}

func (s *boardService) AddMembers(boardPublicID string, userPublicIDs []string) error {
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
	return s.boardRepo.AddMembers(uint(board.InternalID), newMemberIDs)
}

func (s *boardService) RemoveMembers(boardPublicID string, userPublicIDs []string) error {
	//cek board
	board, err := s.boardRepo.FindByPublicID(boardPublicID)
	if err != nil {
		return errors.New("board not found")
	}

	// cek user
	var userInternalIDs []uint
	for _, userPublicID := range userPublicIDs {
		user, err := s.userRepo.FindByPublicID(userPublicID)
		if err != nil {
			return errors.New("user not found: " + userPublicID)
		}
		userInternalIDs = append(userInternalIDs, uint(user.InternalID))
	}

	//cek keanggotaan
	existingMembers, err := s.boardMemberRepo.GetMembers(board.PublicID.String())
	if err != nil {
		return err
	}
	// cek cepat menggunakan map
	memberMap := make(map[uint]bool)
	for _, member := range existingMembers {
		memberMap[uint(member.InternalID)] = true // hasilnya= memberMap[1] = true
	}

	var memberToRemove []uint // user yang akan dihapus
	for _, userID := range userInternalIDs {
		if memberMap[userID] {
			memberToRemove = append(memberToRemove, userID)
		}
	}

	return s.boardRepo.RemoveMembers(uint(board.InternalID), memberToRemove)
}

func (s *boardService) GetAllByUserPaginate(userID, filter, sort string, limit, offset int) ([]models.Board, int64, error) {
	return s.boardRepo.FindAllByUserPaginate(userID, filter, sort, limit, offset)
}

func (s *boardService) GetAllPaginate(filter, sort string, limit, offset int) ([]models.Board, int64, error) {
	return s.boardRepo.FindAllPaginate(filter, sort, limit, offset)
}

func (s *boardService) GetMembers(boardPublicID string) ([]models.User, error) {
	// pastikan board ada
	_, err := s.boardRepo.FindByPublicID(boardPublicID)
	if err != nil {
		return nil, errors.New("board not found")
	}

	return s.boardMemberRepo.GetMembers(boardPublicID)
}
