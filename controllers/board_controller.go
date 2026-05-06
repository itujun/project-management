package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/services"
	"github.com/itujun/project-management/utils"
)

type BoardController struct {
	service services.BoardService
}

func NewBoardController(s services.BoardService) *BoardController {
	return &BoardController{service: s}
}

func (c *BoardController) CreateBoard(ctx *fiber.Ctx) error {
	board := new(models.Board) // variabel penampung board

	if err := ctx.BodyParser(board); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}

	if err := c.service.CreateBoard(board); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Membuat Board", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Membuat Board", board)
}
