package repository

import (
	"context"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/shopspring/decimal"
)

type TransactionRepository interface {
	Create(ctx context.Context, account *model.Transaction) error
	// GetBalanceByAccountId returns the sum of the account's transaction
	// amounts, or zero when it has none.
	GetBalanceByAccountId(ctx context.Context, accountId uint) (decimal.Decimal, error)
}
