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
