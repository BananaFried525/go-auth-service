package usecase

import (
	"github.com/go_auth_service/src/internal/entity"
)

type AuthUseCase interface {
	GetAnonymousToken() (*entity.Auth, error)
	VerifyToken(token string) error
}
