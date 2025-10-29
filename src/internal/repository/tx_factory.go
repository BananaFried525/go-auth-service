package repository

import "context"

type TxWork interface {
	RoleRepository() RoleRepository
	Done(err error) error
}

type TxFactory interface {
	New(ctx context.Context) (TxWork, error)
}
