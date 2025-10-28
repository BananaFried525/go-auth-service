package validate

import (
	"github.com/go-playground/validator/v10"
	"github.com/go_auth_service/src/internal/adapter/http/request"
	"github.com/gofiber/fiber/v2"
)

func GetAnonymousToken(c *fiber.Ctx) (*request.GetAnonymousTokenRequest, error) {
	var request request.GetAnonymousTokenRequest
	if err := c.BodyParser(&request); err != nil {
		return nil, err
	}

	v := validator.New()
	if err := v.Struct(request); err != nil {
		return nil, err
	}

	return &request, nil
}
