package controllers

import (
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/itujun/project-management/models"
	"github.com/itujun/project-management/services"
	"github.com/itujun/project-management/utils"
	"github.com/jinzhu/copier"
)

type UserController struct {
	service services.UserService
}

func NewUserController(s services.UserService) *UserController {
	return &UserController{service: s}
}

func (c *UserController) Register(ctx *fiber.Ctx) error {
	user := &models.User{} // variabel penampung user

	if err := ctx.BodyParser(user); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Parsing Data", err.Error())
	}

	if err := c.service.RegisterUser(user); err != nil {
		return utils.BadRequestResponse(ctx, "Gagal Membuat User", err.Error())
	}

	var userResp models.UserResponse
	_ = copier.Copy(&userResp, &user)

	return utils.SuccessResponse(ctx, "Berhasil Membuat User", userResp)
}

func (c *UserController) Login(ctx *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := ctx.BodyParser(&body); err != nil {
		return utils.BadRequestResponse(ctx, "Invalid Request", err.Error())
	}

	user, err := c.service.LoginUser(body.Email, body.Password)
	if err != nil {
		return utils.UnauthorizedResponse(ctx, "Login Failed", err.Error())
	}

	token, _ := utils.GenerateJWTToken(user.InternalID, user.Role, user.Email, user.PublicID)
	refreshToken, _ := utils.GenerateJWTRefreshToken(user.InternalID)

	var userResp models.UserResponse
	_ = copier.Copy(&userResp, &user)

	return utils.SuccessResponse(ctx, "Login Success", fiber.Map{
		"access_token":  token,
		"refresh_token": refreshToken,
		"user":          userResp,
	})
}

func (c *UserController) GetUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	user, err := c.service.GetByPublicID(id)
	if err != nil {
		return utils.NotFoundResponse(ctx, "User Not Found", err.Error())
	}

	var userResp models.UserResponse
	err = copier.Copy(&userResp, &user)
	if err != nil {
		return utils.BadRequestResponse(ctx, "Intrnal Server Error", err.Error())
	}

	return utils.SuccessResponse(ctx, "User Found", userResp)
}

func (c *UserController) GetUserPagination(ctx *fiber.Ctx) error {
	// contoh url: /users/page?page=1&limit=10&sort=-id&filter=jun

	// variabel penampung query parameter
	page, _ := strconv.Atoi(ctx.Query("page", "1"))    // default page = 1
	limit, _ := strconv.Atoi(ctx.Query("limit", "10")) // default limit = 10
	offset := (page - 1) * limit
	filter := ctx.Query("filter", "") // default filter = ""
	sort := ctx.Query("sort", "")     // default sort = ""

	users, total, err := c.service.GetAllPagination(filter, sort, limit, offset)
	if err != nil {
		return utils.BadRequestResponse(ctx, "Failed to get users", err.Error())
	}

	var userResp []models.UserResponse
	_ = copier.Copy(&userResp, &users)

	meta := utils.PaginationMeta{
		Page:      page,
		Limit:     limit,
		Total:     int(total),
		TotalPage: int(math.Ceil(float64(total) / float64(limit))),
		Filter:    filter,
		Sort:      sort,
	}

	if total == 0 {
		return utils.NotFoundPaginationResponse(ctx, "Users not found", userResp, meta)
	}

	return utils.SuccessPaginationResponse(ctx, "User Found", userResp, meta)
}

func (c *UserController) UpdateUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")

	// parsing dari uuid ke string
	publicID, err := uuid.Parse(id)
	if err != nil {
		return utils.BadRequestResponse(ctx, "Invalid ID format", err.Error())
	}

	var user models.User
	if err := ctx.BodyParser(&user); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal Parsing Data", err.Error())
	}
	user.PublicID = publicID

	if err := c.service.UpdateUser(&user); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal Update User", err.Error())
	}

	userUpdated, err := c.service.GetByPublicID(id)
	if err != nil {
		return utils.NotFoundResponse(ctx, "User Not Found", err.Error())
	}

	var userResp models.UserResponse
	err = copier.Copy(&userResp, &userUpdated)
	if err != nil {
		return utils.InternalServerErrorResponse(ctx, "Error Copy Data", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Update Data", userResp)
}

func (c *UserController) DeleteUser(ctx *fiber.Ctx) error {
	id, _ := strconv.Atoi(ctx.Params("id"))

	if err := c.service.DeleteUser(uint(id)); err != nil {
		return utils.InternalServerErrorResponse(ctx, "Gagal Delete User", err.Error())
	}

	return utils.SuccessResponse(ctx, "Berhasil Delete User", nil)
}
