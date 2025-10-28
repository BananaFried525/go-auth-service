package router

import (
	"github.com/go_auth_service/src/internal/adapter/http/handler"
	"github.com/gofiber/fiber/v2"
)

func AuthRouters(app *fiber.App, authHandler handler.AuthHandler) {
	v1 := app.Group("/v1")
	{
		authGroup := v1.Group("/auth")
		authGroup.Post("/anonymous", authHandler.GetAnonymousToken)
	}
}
