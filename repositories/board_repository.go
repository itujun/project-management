package repositories

import (
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

type BoardRepository interface {
	Create(board *models.Board) error
	Update(board *models.Board) error
	FindByPublicID(publicId string) (*models.Board, error)
}

type boardRepository struct {
}

func NewBoardRepository() BoardRepository {
	return &boardRepository{}
}

func (r *boardRepository) Create(board *models.Board) error {
	return config.DB.Create(board).Error
}

func (r *boardRepository) Update(board *models.Board) error {
	return config.DB.Model(&models.Board{}).Where("public_id = ?", board.PublicID).Updates(map[string]interface{}{
		"title":       board.Title,
		"description": board.Description,
		"due_date":    board.DueDate,
	}).Error
}

func (r *boardRepository) FindByPublicID(publicId string) (*models.Board, error) {
	var board models.Board
	err := config.DB.Where("public_id = ?", publicId).First(&board).Error
	return &board, err
}
