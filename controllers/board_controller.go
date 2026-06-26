package controllers

import (
	"errors"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/services"
	"github.com/itujun/project-management/utils"
	"gorm.io/gorm"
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

func (c *BoardController) GetMyBoardPaginate(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*jwt.Token) // ambil context user
	claims := user.Claims.(jwt.MapClaims)   // ambil claim user
	userID := claims["pub_id"].(string)     // ambil id user

	page, _ := strconv.Atoi(ctx.Query("page", "1"))    // default page = 1
	limit, _ := strconv.Atoi(ctx.Query("limit", "10")) // default limit = 10
	offset := (page - 1) * limit                       // hitung offset

	filter := ctx.Query("filter", "")
	sort := ctx.Query("sort", "")

	boards, total, err := c.service.GetAllByUserPaginate(userID, filter, sort, limit, offset)
	if err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal mengambil Data Board", err.Error())
	}

	meta := utils.PaginationMeta{
		Page:      page,
		Limit:     limit,
		Total:     int(total),
		TotalPage: int(math.Ceil(float64(total) / float64(limit))),
		Filter:    filter,
		Sort:      sort,
	}
	return utils.SuccessPaginationResponse(ctx, "Berhasil mengambil Data Board", boards, meta)
}

func (c *BoardController) GetBoardPaginate(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	role, ok := claims["role"].(string)
	if !ok {
		return utils.UnauthorizedResponse(ctx, "Unauthorized", "invalid role")
	}

	if role != "admin" {
		return utils.ForbiddenResponse(ctx, "Forbidden", "only admin can access this endpoint")
	}

	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	filter := ctx.Query("filter", "")
	sort := ctx.Query("sort", "")

	boards, total, err := c.service.GetAllPaginate(filter, sort, limit, offset)
	if err != nil {
		return utils.InternalServerErrorResponse(
			ctx,
			"Gagal mengambil data board",
			err.Error(),
		)
	}

	meta := utils.PaginationMeta{
		Page:      page,
		Limit:     limit,
		Total:     int(total),
		TotalPage: int(math.Ceil(float64(total) / float64(limit))),
	}

	return utils.SuccessPaginationResponse(
		ctx,
		"Berhasil mengambil data board",
		boards,
		meta,
	)
}

func (c *BoardController) GetBoardByID(ctx *fiber.Ctx) error {
	// Ambil data user dari JWT
	user := ctx.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	role, ok := claims["role"].(string)
	if !ok {
		return utils.UnauthorizedResponse(
			ctx,
			"Unauthorized",
			"invalid role",
		)
	}

	// Hanya admin yang boleh mengakses
	if role != "admin" {
		return utils.ForbiddenResponse(
			ctx,
			"Forbidden",
			"only admin can access this resource",
		)
	}

	boardID := ctx.Params("id")
	if boardID == "" {
		return utils.BadRequestResponse(
			ctx,
			"Board ID is required",
			"missing board id",
		)
	}

	board, err := c.service.GetBoardByPublicID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.NotFoundResponse(
				ctx,
				"Board not found",
				err.Error(),
			)
		}

		return utils.InternalServerErrorResponse(
			ctx,
			"Failed to get board",
			err.Error(),
		)
	}

	return utils.SuccessResponse(
		ctx,
		"Successfully get board",
		board,
	)
}

func (c *BoardController) GetBoardMembers(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")

	members, err := c.service.GetMembers(publicID)
	if err != nil {
		return utils.NotFoundResponse(
			ctx,
			"Board Not Found",
			err.Error(),
		)
	}

	return utils.SuccessResponse(
		ctx,
		"Berhasil Mengambil Member Board",
		members,
	)
}
