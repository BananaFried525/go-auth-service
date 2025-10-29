package usecase

import (
	"context"
	"strconv"

	"github.com/go_auth_service/src/internal/entity"
	"github.com/go_auth_service/src/internal/repository"
)

type AuthUseCaseImpl struct {
	txFactory repository.TxFactory
	cacheRepo repository.CacheRepository
}

func NewAuthUseCase(txFactory repository.TxFactory, cacheRepo repository.CacheRepository) AuthUseCase {
	return &AuthUseCaseImpl{txFactory: txFactory, cacheRepo: cacheRepo}
}

// GetAnonymousToken implements AuthUseCase.
func (a *AuthUseCaseImpl) GetAnonymousToken(sessionId string) (*entity.Auth, error) {
	ctx := context.Background()
	tx, err := a.txFactory.New(ctx)
	if err != nil {
		return nil, err
	}

	// Start transaction
	var auth *entity.Auth
	txError := func() error {
		role, err := tx.RoleRepository().GetRole(ctx, 2)
		if err != nil {
			return err
		}

		auth = &entity.Auth{Id: strconv.Itoa(role.ID), AccessToken: role.Name, Data: role}
		return nil
	}()
	// End transaction

	return auth, tx.Done(txError)
}

// VerifyToken implements AuthUseCase.
func (a *AuthUseCaseImpl) VerifyToken(token string) error {
	panic("unimplemented")
}
