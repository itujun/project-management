package controllers

import (
	"github.com/gofiber/fiber/v2"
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
