package persistence

import (
	"context"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/persistence/generated"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type transactionRepository struct {
	db *gorm.DB
}

var _ repository.TransactionRepository = (*transactionRepository)(nil)

func NewTransactionRepository(db *gorm.DB) repository.TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, transaction *model.Transaction) error {
	return gorm.G[model.Transaction](dbFrom(ctx, r.db)).Create(ctx, transaction)
}

// GetBalanceByAccountId returns the sum of the account's transaction amounts,
// or zero when it has none. Amounts are stored signed (debits negative,
// credits positive), so the sum is the balance.
// GORM adds the soft-delete filter (deleted_at IS NULL) automatically.
func (r *transactionRepository) GetBalanceByAccountId(ctx context.Context, accountId uint) (decimal.Decimal, error) {
	var balance decimal.Decimal
	err := gorm.G[model.Transaction](dbFrom(ctx, r.db)).
		Select("COALESCE(SUM(amount), 0)").
		Where(generated.Transaction.AccountId.Eq(accountId)).
		Scan(ctx, &balance)
	return balance, err
}
