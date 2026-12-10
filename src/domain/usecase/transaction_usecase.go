package usecase

import (
	"context"
	"errors"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/shopspring/decimal"
)

var (
	ErrOperationTypeInvalid = errors.New("invalid operation type")
	ErrNotEnoughCredit      = errors.New("not enough credit in the account")
)

type ITransactionUsecase interface {
	Create(context context.Context, data *model.CreateTransactionRequest) (*model.Transaction, error)
}

type TransactionUsecase struct {
	repo                 repository.TransactionRepository
	transactor           repository.Transactor
	accountUsecase       *AccountUsecase
	operationTypeUsecase *OperationTypeUsecase
}

func NewTransactionUsecase(repo repository.TransactionRepository, transactor repository.Transactor, accountUsecase *AccountUsecase, operationTypeUsecase *OperationTypeUsecase) *TransactionUsecase {
	logging.Debug("creating transaction_usecase...")
	return &TransactionUsecase{
		repo:                 repo,
		transactor:           transactor,
		accountUsecase:       accountUsecase,
		operationTypeUsecase: operationTypeUsecase,
	}
}

func (uc *TransactionUsecase) Create(ctx context.Context, data *model.CreateTransactionRequest) (*model.Transaction, error) {
	operationType, err := uc.operationTypeUsecase.GetById(ctx, uint(data.OperationTypeId))
	if err != nil {
		return nil, err
	}
	requested := decimal.NewFromFloat(data.Amount)
	amount, err := uc.formatAmount(operationType.Type, &requested)
	if err != nil {
		return nil, err
	}

	var transaction *model.Transaction
	err = uc.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		// Locking the account row makes concurrent transactions on the same
		// account wait here until this one commits, so the balance read by
		// checkCredit cannot change before the insert below.
		account, err := uc.accountUsecase.GetByIdForUpdate(ctx, uint(data.AccountId))
		if err != nil {
			return err
		}
		if operationType.Type == model.OperationKindDebit {
			if err := uc.checkCredit(ctx, account.ID, requested); err != nil {
				return err
			}
		}
		// GORM fills account_id and operation_type_id from the relations on create.
		transaction = &model.Transaction{
			Account:       account,
			OperationType: operationType,
			Amount:        amount,
		}
		return uc.repo.Create(ctx, transaction)
	})
	if err != nil {
		return nil, err
	}
	return transaction, nil
}

// checkCredit returns ErrNotEnoughCredit when the account balance is lower
// than the amount to withdraw.
func (uc *TransactionUsecase) checkCredit(ctx context.Context, accountId uint, withdraw decimal.Decimal) error {
	balance, err := uc.repo.GetBalanceByAccountId(ctx, accountId)
	if err != nil {
		return err
	}
	if withdraw.GreaterThan(balance) {
		return ErrNotEnoughCredit
	}
	return nil
}

func (uc *TransactionUsecase) formatAmount(kind model.OperationKind, amount *decimal.Decimal) (decimal.Decimal, error) {
	var multiplyBy int64
	switch kind {
	case model.OperationKindDebit:
		multiplyBy = -1
	case model.OperationKindCredit:
		multiplyBy = 1
	default:
		return decimal.Zero, ErrOperationTypeInvalid
	}
	return amount.Mul(decimal.NewFromInt(multiplyBy)), nil
}
