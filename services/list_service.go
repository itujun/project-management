package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/repositories"
	"github.com/itujun/project-management/utils"
)

type listService struct {
	listRepo    repositories.ListRepository
	boardRepo   repositories.BoardRepository
	listPosRepo repositories.ListPositionRepository
}

type ListWithOrder struct {
	Positions []uuid.UUID
	Lists     []models.List
}

type ListService interface {
	GetByBoardID(boardPublicID string) (*ListWithOrder, error)
	GetByID(id uint) (*models.List, error)
	GetByPublicID(publicID string) (*models.List, error)
	Create(list *models.List) error
	Update(list *models.List) error
	Delete(id uint) error
	UpdatePositions(boardPublicID string, position []uuid.UUID) error
}

func NewListService(listRepo repositories.ListRepository, boardRepo repositories.BoardRepository, listPosRepo repositories.ListPositionRepository) ListService {
	return &listService{listRepo, boardRepo, listPosRepo}
}

func (s *listService) GetByBoardID(boardPublidID string) (*ListWithOrder, error) {
	// verifikasi board
	_, err := s.boardRepo.FindByPublicID(boardPublidID)
	if err != nil {
		return nil, errors.New("board not found")
	}

	position, err := s.listPosRepo.GetListOrder(boardPublidID)
	if err != nil {
		return nil, errors.New("failed to get list order : " + err.Error())
	}

	lists, err := s.listRepo.FindByBoardID(boardPublidID)
	if err != nil {
		return nil, errors.New("failed to get list : " + err.Error())
	}

	//sorting by position
	orderedLists := utils.SortListsByPosition(lists, position)

	return &ListWithOrder{
		Positions: position,
		Lists:     orderedLists,
	}, nil
}
