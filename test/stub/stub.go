// Package stub holds in-memory test doubles for the domain repository
// interfaces, shared by the test packages under test/.
package stub

import (
	"context"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/shopspring/decimal"
)

// CreatedAccountID is the id AccountRepository.Create assigns.
const CreatedAccountID = 42

// CreatedTransactionID is the id TransactionRepository.Create assigns.
const CreatedTransactionID = 7

// AccountRepository implements repository.AccountRepository with fixed results.
type AccountRepository struct {
	Account   *model.Account
	FindErr   error
	Exists    bool
	ExistsErr error
	CreateErr error

	Created         *model.Account
	FindID          uint
	FindForUpdateID uint
}

var _ repository.AccountRepository = (*AccountRepository)(nil)

func (s *AccountRepository) Create(_ context.Context, account *model.Account) error {
	if s.CreateErr != nil {
		return s.CreateErr
	}
	account.ID = CreatedAccountID
	s.Created = account
	return nil
}

func (s *AccountRepository) FindByID(_ context.Context, id uint) (*model.Account, error) {
	s.FindID = id
	return s.Account, s.FindErr
}

func (s *AccountRepository) FindByIDForUpdate(_ context.Context, id uint) (*model.Account, error) {
	s.FindForUpdateID = id
	return s.Account, s.FindErr
}

func (s *AccountRepository) ExistsByDocNumber(_ context.Context, _ string) (bool, error) {
	return s.Exists, s.ExistsErr
}

// OperationTypeRepository implements repository.OperationTypeRepository.
type OperationTypeRepository struct {
	OperationType *model.OperationType
	Err           error
}

var _ repository.OperationTypeRepository = (*OperationTypeRepository)(nil)

func (s *OperationTypeRepository) GetById(_ context.Context, _ uint) (*model.OperationType, error) {
	return s.OperationType, s.Err
}

// TransactionRepository implements repository.TransactionRepository.
type TransactionRepository struct {
	Balance    decimal.Decimal
	BalanceErr error
	CreateErr  error

	BalanceCalls int
	Created      *model.Transaction
}

var _ repository.TransactionRepository = (*TransactionRepository)(nil)

func (s *TransactionRepository) Create(_ context.Context, transaction *model.Transaction) error {
	if s.CreateErr != nil {
		return s.CreateErr
	}
	transaction.ID = CreatedTransactionID
	s.Created = transaction
	return nil
}

func (s *TransactionRepository) GetBalanceByAccountId(_ context.Context, _ uint) (decimal.Decimal, error) {
	s.BalanceCalls++
	return s.Balance, s.BalanceErr
}

// Transactor runs fn directly and counts the calls.
type Transactor struct {
	Calls int
}

var _ repository.Transactor = (*Transactor)(nil)

func (s *Transactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	s.Calls++
	return fn(ctx)
}
