package usecase

import (
	"context"
	"strconv"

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
func (a *AuthUseCaseImpl) GetAnonymousToken(sessionId string) (*entity.Auth, error) {
	ctx := context.Background()
	role, err := a.authRepo.GetRole(ctx, 2)
	if err != nil {
		return nil, err
	}

	return &entity.Auth{Id: strconv.Itoa(role.ID), AccessToken: role.Name, Data: role}, nil
}

// VerifyToken implements AuthUseCase.
func (a *AuthUseCaseImpl) VerifyToken(token string) error {
	panic("unimplemented")
}
