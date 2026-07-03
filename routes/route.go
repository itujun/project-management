package routes

import (
	"log"

	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/itujun/project-management/config"
	"github.com/itujun/project-management/controllers"
	"github.com/itujun/project-management/utils"
	"github.com/joho/godotenv"
)

func Setup(
	app *fiber.App,
	uc *controllers.UserController,
	bc *controllers.BoardController,
	lc *controllers.ListController,
	cc *controllers.CardController,
) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// routes
	app.Post("/v1/auth/register", uc.Register)
	app.Post("/v1/auth/login", uc.Login)

	// JWT protected routes
	api := app.Group("/api/v1", jwtware.New(jwtware.Config{
		SigningKey: []byte(config.AppConfig.JWTSecret),
		ContextKey: "user",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return utils.UnauthorizedResponse(c, "Error unauthorized", err.Error())
		},
	}))

	userGroup := api.Group("/users")
	userGroup.Get("/page", uc.GetUserPagination)
	userGroup.Get("/:id", uc.GetUser) // /api/v1/users/:id
	userGroup.Put("/:id", uc.UpdateUser)
	userGroup.Delete("/:id", uc.DeleteUser)

	boardGroup := api.Group("/boards")
	boardGroup.Post("/", bc.CreateBoard)
	boardGroup.Get("/:id", bc.GetBoardByID)
	boardGroup.Put("/:id", bc.UpdateBoard)
	boardGroup.Get("/:id/members", bc.GetBoardMembers)
	boardGroup.Post("/:id/members", bc.AddBoardMembers)
	boardGroup.Delete("/:id/members", bc.RemoveBoardMembers)
	boardGroup.Get("/", bc.GetBoardPaginate)
	boardGroup.Get("/my", bc.GetMyBoardPaginate)
	boardGroup.Get("/:board_id/lists", lc.GetListOnBoard)
	boardGroup.Put("/:board_id/positions", lc.UpdateListPositions)

	listGroup := api.Group("/lists")
	listGroup.Post("/", lc.CreateList)
	listGroup.Put("/:id", lc.UpdateList)
	listGroup.Delete("/:id", lc.DeleteList)
	listGroup.Get("/:id/cards", cc.GetCardsByListID)

	//card
	cardGroup := api.Group("/cards")
	cardGroup.Post("/", cc.CreateCard)
	cardGroup.Put("/:id", cc.UpdateCard)
	cardGroup.Delete("/:id", cc.DeleteCard)
	cardGroup.Get("/:id", cc.GetCardDetail)

	cardGroup.Get("/:id/assignees", cc.GetAssignees)
	cardGroup.Post("/:id/assignees", cc.UpdateAssignees)

	// card attachment
	// cardGroup.Post(":id/attachments", cc.UploadAttachment)                        //upload
	// cardGroup.Get(":id/attachments", cc.GetAttachment)                            //get list attachemnts
	// cardGroup.Delete("/:card_id/attachments/:attachment_id", cc.DeleteAttachment) //delete
}
