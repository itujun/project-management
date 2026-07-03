package controllers

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/services"
	"github.com/itujun/project-management/utils"
)

type CardController struct {
	service services.CardService
}

func NewCardController(s services.CardService) *CardController {
	return &CardController{service: s}
}

func (c *CardController) CreateCard(ctx *fiber.Ctx) error {
	type CreateCardRequest struct {
		ListPublicID string    `json:"list_id"`
		Title        string    `json:"title"`
		Description  string    `json:"description"`
		DueDate      time.Time `json:"due_date"`
		Position     int       `json:"position"`
	}

	var req CreateCardRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal mengambil data", err.Error())
	}

	card := &models.Card{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     &req.DueDate,
		Position:    req.Position,
	}

	fmt.Println("rq listid: ", req)
	if err := c.service.Create(card, req.ListPublicID); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal membuat card", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil membuat card", card)
}

func (c *CardController) UpdateCard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")

	type updateCardRequest struct {
		ListPublicID string     `json:"list_id"`
		Title        string     `json:"title"`
		Description  string     `json:"description"`
		DueDate      *time.Time `json:"due_date"`
		Position     int        `json:"position"`
	}

	var req updateCardRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal parsing data", err.Error())
	}

	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}

	card := &models.Card{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate,
		Position:    req.Position,
		PublicID:    uuid.MustParse(publicID),
	}

	if err := c.service.Update(card, req.ListPublicID); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal mengupdate card", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil mengupdate card", card)
}

func (c *CardController) DeleteCard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")

	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}

	card, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "Card Not Found", err.Error())
	}

	if err := c.service.Delete(uint(card.InternalID)); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal menghapus card", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil menghapus card", nil)
}

func (c *CardController) GetCardDetail(ctx *fiber.Ctx) error {
	cardPublicID := ctx.Params("id")

	card, err := c.service.GetByPublicID(cardPublicID)
	if err != nil {
		return utils.InternalServerErrorResponse(ctx, "Error saat mengambil data", err.Error())
	}
	if card == nil {
		return utils.NotFoundResponse(ctx, "Card Not Found", err.Error())
	}

	return utils.SuccessResponse(ctx, "Card Found", card)
}

func (c *CardController) GetCardsByListID(ctx *fiber.Ctx) error {
	listPublicID := ctx.Params("id")

	if _, err := uuid.Parse(listPublicID); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid List ID", err.Error())
	}

	cards, err := c.service.GetByListID(listPublicID)
	if err != nil {
		return utils.NotFoundResponse(ctx, "Cards Not Found", err.Error())
	}

	return utils.SuccessResponse(ctx, "Success", cards)
}

type updateAssigneeRequest struct {
	UserID []string `json:"user_id"`
}

func (c *CardController) UpdateAssignees(ctx *fiber.Ctx) error {

	cardID := ctx.Params("id")

	var req updateAssigneeRequest

	if err := ctx.BodyParser(&req); err != nil {
		return utils.BadRequestResponse(
			ctx,
			"Invalid request",
			err.Error(),
		)
	}

	if err := c.service.UpdateAssignees(
		cardID,
		req.UserID,
	); err != nil {

		return utils.InternalServerErrorResponse(
			ctx,
			"Failed update assignee",
			err.Error(),
		)
	}

	return utils.SuccessResponse(
		ctx,
		"Success",
		nil,
	)
}

func (c *CardController) GetAssignees(ctx *fiber.Ctx) error {

	cardID := ctx.Params("id")

	assignees, err := c.service.GetAssignees(cardID)

	if err != nil {
		return utils.InternalServerErrorResponse(
			ctx,
			"Failed",
			err.Error(),
		)
	}

	return utils.SuccessResponse(
		ctx,
		"Success",
		assignees,
	)
}
