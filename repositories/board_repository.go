package repositories

import (
	"time"

	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

type BoardRepository interface {
	Create(board *models.Board) error
	Update(board *models.Board) error
	FindByPublicID(publicId string) (*models.Board, error)
	AddMembers(boardID uint, userIDs []uint) error
	RemoveMembers(boardID uint, userIDs []uint) error
	FindAllByUserPaginate(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error)
	FindAllPaginate(filter, sort string, limit, offset int) ([]models.Board, int64, error)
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

func (r *boardRepository) AddMembers(boardID uint, userIDs []uint) error {
	if len(userIDs) == 0 {
		return nil
	}
	now := time.Now()
	var members []models.BoardMember
	for _, useriD := range userIDs {
		members = append(members, models.BoardMember{
			BoardID:  int64(boardID),
			UserID:   int64(useriD),
			JoinedAt: now,
		})
	}
	return config.DB.Create(&members).Error
}

func (r *boardRepository) RemoveMembers(boardID uint, userIDs []uint) error {
	if len(userIDs) == 0 {
		return nil
	}
	return config.DB.Where("board_internal_id = ? AND user_internal_id IN (?)", boardID, userIDs).Delete(&models.BoardMember{}).Error
}

func (r *boardRepository) FindAllByUserPaginate(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error) {
	var board []models.Board
	var total int64

	query := config.DB.
		Model(&models.Board{}).
		Where("owner_public_id = ? OR internal_id IN ("+
			"SELECT board_members.board_internal_id FROM board_members "+
			"JOIN users ON users.internal_id = board_members.user_internal_id "+
			"WHERE users.public_id = ?)", userPublicID, userPublicID)

	//filtering
	if filter != "" {
		filterPattern := "%" + filter + "%"
		query = query.Where("title ILIKE ?", filterPattern)
	}

	//count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	//sorting default by created at
	if sort != "" {
		query = query.Order(sort)
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.Limit(limit).Offset(offset).Find(&board).Error; err != nil {
		return nil, 0, err
	}

	return board, total, nil
}

func (r *boardRepository) FindAllPaginate(filter, sort string, limit, offset int) ([]models.Board, int64, error) {
	var boards []models.Board
	var total int64

	query := config.DB.Model(&models.Board{})

	// filtering
	if filter != "" {
		filterPattern := "%" + filter + "%"
		query = query.Where("title ILIKE ?", filterPattern)
	}

	// total data
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// sorting
	if sort != "" {
		query = query.Order(sort)
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.
		Limit(limit).
		Offset(offset).
		Find(&boards).Error; err != nil {
		return nil, 0, err
	}

	return boards, total, nil
}
