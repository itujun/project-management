package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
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
	var userID uuid.UUID
	var err error

	board := new(models.Board)              // variabel penampung board
	user := ctx.Locals("user").(*jwt.Token) // ambil context user
	claims := user.Claims.(jwt.MapClaims)

	if err := ctx.BodyParser(board); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}

	userID, err = uuid.Parse(claims["pub_id"].(string))
	if err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}
	board.OwnerPublicID = userID

	if err := c.service.CreateBoard(board); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Membuat Board", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Membuat Board", board)
}

func (c *BoardController) UpdateBoard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	board := new(models.Board)

	if err := ctx.BodyParser(board); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}

	existingBoard, err := c.service.GetBoardByPublicID(publicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "Board Not Found", err.Error())
	}
	board.InternalID = existingBoard.InternalID
	board.PublicID = existingBoard.PublicID
	board.OwnerID = existingBoard.OwnerID
	board.OwnerPublicID = existingBoard.OwnerPublicID
	board.CreatedAt = existingBoard.CreatedAt

	if err := c.service.UpdateBoard(board); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Update Board", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Update Board", board)
}

func (c *BoardController) AddBoardMembers(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id") // ambil id board

	var userIDs []string // variabel penampung id user di body

	if err := ctx.BodyParser(&userIDs); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}

	if err := c.service.AddMembers(publicID, userIDs); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Menambahkan Member", err.Error())
	}
	return utils.SuccessResponse(ctx, "Berhasil Menambahkan Member", nil)
}

func (c *BoardController) RemoveBoardMembers(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id") // ambil id board

	var userIDs []string // variabel penampung id user di body

	if err := ctx.BodyParser(&userIDs); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}

	if err := c.service.RemoveMembers(publicID, userIDs); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Menghapus Member", err.Error())
	}
	return utils.SuccessResponse(ctx, "Berhasil Menghapus Member", nil)
}
