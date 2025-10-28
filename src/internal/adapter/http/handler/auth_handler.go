package handler

import (
	"github.com/go_auth_service/src/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler interface {
	GetAnonymousToken(c *fiber.Ctx) error
}

type AuthHandlerImpl struct {
	useCase usecase.AuthUseCase
}

func NewAuthHandler(authUseCase usecase.AuthUseCase) AuthHandler {
	return &AuthHandlerImpl{useCase: authUseCase}
}

func (a *AuthHandlerImpl) GetAnonymousToken(c *fiber.Ctx) error {
	auth, err := a.useCase.GetAnonymousToken()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(err)
	}

	return c.Status(fiber.StatusOK).JSON(auth)
}
