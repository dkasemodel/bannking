package persistence

import (
	"context"
	"errors"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/persistence/generated"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type accountRepository struct {
	db *gorm.DB
}

var _ repository.AccountRepository = (*accountRepository)(nil)

func NewAccountRepository(db *gorm.DB) repository.AccountRepository {
	return &accountRepository{db: db}
}

// Create uses the GORM generics API for a simple insert.
func (r *accountRepository) Create(ctx context.Context, account *model.Account) error {
	return gorm.G[model.Account](dbFrom(ctx, r.db)).Create(ctx, account)
}

// FindByID uses a generated field helper for a type-safe condition.
// GORM adds the soft-delete filter (deleted_at IS NULL) automatically.
func (r *accountRepository) FindByID(ctx context.Context, id uint) (*model.Account, error) {
	account, err := gorm.G[model.Account](dbFrom(ctx, r.db)).
		Where(generated.Account.ID.Eq(id)).
		Take(ctx)
	return toDomainResult(account, err)
}

// FindByIDForUpdate loads the account with SELECT ... FOR UPDATE. The row
// stays locked until the surrounding transaction ends, so it must be called
// inside Transactor.WithinTransaction; outside one the lock is released as
// soon as the statement finishes.
func (r *accountRepository) FindByIDForUpdate(ctx context.Context, id uint) (*model.Account, error) {
	account, err := gorm.G[model.Account](dbFrom(ctx, r.db), clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Where(generated.Account.ID.Eq(id)).
		Take(ctx)
	return toDomainResult(account, err)
}

// ExistsByDocNumber reports whether an account that is not soft-deleted
// already uses docNumber. GORM adds deleted_at IS NULL automatically, which
// matches the partial unique index on doc_number.
func (r *accountRepository) ExistsByDocNumber(ctx context.Context, docNumber string) (bool, error) {
	count, err := gorm.G[model.Account](dbFrom(ctx, r.db)).
		Where(generated.Account.DocNumber.Eq(docNumber)).
		Count(ctx, "id")
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func toDomainResult(account model.Account, err error) (*model.Account, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &account, nil
}
