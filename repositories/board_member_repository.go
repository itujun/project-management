package repositories

import (
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

type BoardMemberRepository interface {
	GetMembers(boardPublicId string) ([]models.User, error)
}

type boardMemberRepository struct{}

func NewBoardMemberRepository() BoardMemberRepository {
	return &boardMemberRepository{}
}

func (r *boardMemberRepository) GetMembers(boardPublicId string) ([]models.User, error) {
	var users []models.User
	err := config.DB.
		Model(&models.User{}).
		Select(
			"users.public_id",
			"users.name",
			"users.email",
			"users.role",
			"users.created_at",
			"users.updated_at",
		).
		Joins("JOIN board_members ON board_members.user_internal_id = users.internal_id").
		Joins("JOIN boards ON boards.internal_id = board_members.board_internal_id").
		Where("boards.public_id = ?", boardPublicId).
		Find(&users).Error

	return users, err
}
