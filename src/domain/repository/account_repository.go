package repository

import (
	"context"
	"errors"

	"github.com/dkasemodel/account/src/domain/model"
)

var ErrNotFound = errors.New("not found")

type AccountRepository interface {
	Create(ctx context.Context, account *model.Account) error
	FindByID(ctx context.Context, id uint) (*model.Account, error)
	// FindByIDForUpdate loads the account and locks its row until the
	// surrounding transaction ends. Call it inside Transactor.WithinTransaction.
	FindByIDForUpdate(ctx context.Context, id uint) (*model.Account, error)
	ExistsByDocNumber(ctx context.Context, docNumber string) (bool, error)
}
