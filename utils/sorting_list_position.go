package utils

import (
	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
)

func SortListsByPosition(lists []models.List, order []uuid.UUID) []models.List {
	if len(order) == 0 {
		return lists
	}

	ordered := make([]models.List, 0, len(order))

	listMap := make(map[uuid.UUID]models.List)
	for _, list := range lists {
		listMap[list.PublicID] = list
	}

	// urutkan sesuai order
	for _, publicID := range order {
		if list, ok := listMap[publicID]; ok {
			ordered = append(ordered, list)
		}
	}

	return ordered
}
