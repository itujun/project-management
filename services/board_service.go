package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/repositories"
)

type BoardService interface {
	CreateBoard(board *models.Board) error
}

type boardservice struct {
	boardRepo repositories.BoardRepository
	userRepo  repositories.UserRepository
}

func NewBoardService(boardRepo repositories.BoardRepository, userRepo repositories.UserRepository) BoardService {
	return &boardservice{boardRepo, userRepo}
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
