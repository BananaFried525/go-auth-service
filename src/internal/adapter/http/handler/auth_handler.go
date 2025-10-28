package handler

import (
	"github.com/go_auth_service/src/internal/adapter/http/validate"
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
	request, err := validate.GetAnonymousToken(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err.Error())
	}

	result, err := a.useCase.GetAnonymousToken(request.SessionId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(err)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}
