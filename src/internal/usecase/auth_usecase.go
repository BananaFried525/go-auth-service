package usecase

import (
	"github.com/go_auth_service/src/internal/entity"
	"github.com/go_auth_service/src/internal/repository"
)

type AuthUseCaseImpl struct {
	authRepo repository.AuthRepository
}

func NewAuthUseCase(authRepo repository.AuthRepository) AuthUseCase {
	return &AuthUseCaseImpl{authRepo: authRepo}
}

// GetAnonymousToken implements AuthUseCase.
func (a *AuthUseCaseImpl) GetAnonymousToken() (*entity.Auth, error) {
	panic("unimplemented")
}

// VerifyToken implements AuthUseCase.
func (a *AuthUseCaseImpl) VerifyToken(token string) error {
	panic("unimplemented")
}
