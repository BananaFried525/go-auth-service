package repository

import (
	"context"

	"github.com/go_auth_service/src/internal/infrastructure/model"
)

type RoleRepository interface {
	GetRole(ctx context.Context, id int) (*model.Role, error)
}
