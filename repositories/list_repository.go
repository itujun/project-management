package repositories

import (
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/models"
)

type ListRepository interface {
	CreateList(list *models.List) error
}

type listrepository struct {
}

func NewListRepository() ListRepository {
	return &listrepository{}
}

func (r *listrepository) CreateList(list *models.List) error {
	return config.DB.Create(list).Error
}
