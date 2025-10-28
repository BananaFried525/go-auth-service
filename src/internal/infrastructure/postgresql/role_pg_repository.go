package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/go_auth_service/src/internal/infrastructure/model"
	"github.com/go_auth_service/src/internal/repository"
)

type RolePGRepository struct {
	db *sql.DB
}

func NewRolePGRepository(db *sql.DB) repository.AuthRepository {
	return &RolePGRepository{db: db}
}

func (r *RolePGRepository) GetRole(ctx context.Context, id int) (*model.RolePermission, error) {
	query := fmt.Sprintf("SELECT * FROM role_permission WHERE role_id = %d", id)

	row := r.db.QueryRowContext(ctx, query, id)

	rolePermission := &model.RolePermission{}
	err := row.Scan(&rolePermission)

	return rolePermission, err
}
