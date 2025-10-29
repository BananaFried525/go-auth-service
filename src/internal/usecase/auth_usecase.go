package usecase

import (
	"context"
	"encoding/json"

	"github.com/go_auth_service/src/internal/entity"
	"github.com/go_auth_service/src/internal/repository"
	cacheUtil "github.com/go_auth_service/src/pkg/cache"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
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
	var role entity.RolePermission
	txError := func() error {
		result, err := tx.RoleRepository().GetRole(ctx, 1)
		if err != nil {
			return err
		}

		role.Name = result.Name
		role.Permission = make([]entity.Permission, 0)

		for _, permission := range result.Permission {
			role.Permission = append(role.Permission, entity.Permission{
				Scope:  permission.Scope,
				Action: permission.Action,
			})
		}

		return nil
	}()

	// End transaction
	if err := tx.Done(txError); err != nil {
		log.Error(err.Error())
		return nil, err
	}

	tokenId := uuid.NewString()
	key := cacheUtil.GenerateTokenKey(role.Name, sessionId, tokenId)
	log.Info(key)

	tokenData := map[string]interface{}{
		"id":         tokenId,
		"ip":         "127.0.0.1",
		"session_id": sessionId,
		"role":       role,
	}
	tokenBytes, err := json.Marshal(tokenData)
	if err != nil {
		return nil, err
	}

	err = a.cacheRepo.Set(key, string(tokenBytes))
	if err != nil {
		log.Error(err)
		return nil, err
	}

	return &entity.Auth{Id: uuid.NewString(), AccessToken: tokenId}, nil
}

// VerifyToken implements AuthUseCase.
func (a *AuthUseCaseImpl) VerifyToken(token string) error {
	panic("unimplemented")
}
