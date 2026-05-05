package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/controllers"
	"github.com/itujun/project-management/database/seed"
	"github.com/itujun/project-management/repositories"
	"github.com/itujun/project-management/routes"
	"github.com/itujun/project-management/services"
)

func main() {
	config.LoadEnv()
	config.ConncectDB()

	// seed data
	seed.SeedAdmin()

	app := fiber.New()

	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	// routes
	routes.Setup(app, userController)

	port := config.AppConfig.AppPort
	log.Println("Server is running on port :", port)
	log.Fatal(app.Listen(":" + port))
}
