package postgresql

import (
	"context"
	"database/sql"

	"github.com/go_auth_service/src/internal/repository"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
)

type TxWork struct {
	tx       *sql.Tx
	txId     string
	RoleRepo repository.RoleRepository
}

type TxFactory struct {
	db *sql.DB
}

func NewTxFactory(db *sql.DB) repository.TxFactory {
	return &TxFactory{db: db}
}

func (f *TxFactory) New(ctx context.Context) (repository.TxWork, error) {
	tx, err := f.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	work := &TxWork{tx: tx, txId: uuid.NewString()}
	work.RoleRepo = NewRolePGRepositoryTx(tx)

	return work, nil
}

func (w *TxWork) RoleRepository() repository.RoleRepository {
	return w.RoleRepo
}

func (w *TxWork) Done(err error) error {
	if err != nil {
		log.Error("RollBack")
		return w.tx.Rollback()
	}

	log.Info("Commit")
	return w.tx.Commit()
}
