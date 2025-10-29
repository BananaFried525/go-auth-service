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
	tx *sql.Tx
}

func NewRolePGRepository(db *sql.DB) repository.RoleRepository {
	return &RolePGRepository{db: db}
}

func NewRolePGRepositoryTx(tx *sql.Tx) repository.RoleRepository {
	return &RolePGRepository{tx: tx}
}

func (r *RolePGRepository) GetRole(ctx context.Context, id int) (*model.Role, error) {
	query := fmt.Sprintf(`
		select 
			r.name, 
			p.scope, 
			p.action
		from role r
		left join role_permission rp 
			on r.id = rp.role_id
		left join permission p 
			on rp.permission_id = p.id
		where r.id = %d`, id)

	var rows *sql.Rows
	var err error
	if r.tx != nil {
		rows, err = r.tx.QueryContext(ctx, query)
	} else {
		rows, err = r.db.QueryContext(ctx, query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	role := &model.Role{
		Permission: make([]model.Permission, 0),
	}

	for rows.Next() {
		permission := &model.Permission{}
		err := rows.Scan(&role.Name, &permission.Scope, &permission.Action)
		if err != nil {
			return nil, err
		}

		role.Permission = append(role.Permission, *permission)
	}

	return role, err
}
