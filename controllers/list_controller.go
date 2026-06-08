package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/services"
	"github.com/itujun/project-management/utils"
)

type ListController struct {
	service services.ListService
}

func NewListController(s services.ListService) *ListController {
	return &ListController{service: s}
}

func (c *ListController) CreateList(ctx *fiber.Ctx) error {
	list := new(models.List)
	if err := ctx.BodyParser(list); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Membaca Request", err.Error())
	}
	if err := c.service.Create(list); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Membuat List", err.Error())
	}
	return utils.SuccessResponse(ctx, "Berhasil Membuat List", list)
}

func (c *ListController) UpdateList(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	list := new(models.List)

	if err := ctx.BodyParser(list); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}

	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}

	existingList, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "List Not Found", err.Error())
	}
	list.InternalID = existingList.InternalID
	list.PublicID = existingList.PublicID

	if err := c.service.Update(list); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Update List", err.Error())
	}

	updatedList, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "List Not Found", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Update List", updatedList)
}

func (c *ListController) GetListOnBoard(ctx *fiber.Ctx) error {
	boardPublicID := ctx.Params("board_id")
	if _, err := uuid.Parse(boardPublicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid Board ID format", err.Error())
	}

	lists, err := c.service.GetByBoardID(boardPublicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "Lists Not Found", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Mengambil Lists", lists)
}

func (c *ListController) DeleteList(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}

	list, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "List Not Found", err.Error())
	}

	if err := c.service.Delete(uint(list.InternalID)); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal Menghapus List", err.Error())
	}
	return utils.SuccessResponse(ctx, "Berhasil Menghapus List", publicID)
}

func (c *ListController) UpdateListPositions(ctx *fiber.Ctx) error {
	boardID := ctx.Params("board_id")

	if _, err := uuid.Parse(boardID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid Board ID format", err.Error())
	}

	var positionUUID []uuid.UUID
	if err := ctx.BodyParser(&positionUUID); err != nil {
		// jika gagal, coba parse sebagai array of string
		var positionString []string
		if err := ctx.BodyParser(&positionString); err != nil {
			return utils.BadRequestResponse(ctx, "Invalid position format", err.Error())
		}
		// konversi string ke UUID
		for _, str := range positionString {
			uid, err := uuid.Parse(str)
			if err != nil {
				return utils.BadRequestResponse(ctx, "Invalid position format", err.Error())
			}
			positionUUID = append(positionUUID, uid)
		}
	}
	if err := c.service.UpdatePositions(boardID, positionUUID); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Failed to update list positions", err.Error())
	}
	return utils.SuccessResponse(ctx, "Berhasil Update Posisi Lists", nil)
}
