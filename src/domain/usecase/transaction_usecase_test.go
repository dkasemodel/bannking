package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/test/stub"
	"github.com/shopspring/decimal"
)

func TestTransactionUsecaseCreate(t *testing.T) {
	debit := &model.OperationType{Description: "Withdrawal", Type: model.OperationKindDebit}
	credit := &model.OperationType{Description: "Credit Voucher", Type: model.OperationKindCredit}
	invalid := &model.OperationType{Description: "Broken", Type: "unknown"}
	account := &model.Account{DocNumber: "52998224725"}
	account.ID = 10

	tests := []struct {
		name            string
		amount          string
		operationRepo   *stub.OperationTypeRepository
		accountRepo     *stub.AccountRepository
		transactionRepo *stub.TransactionRepository
		wantErr         error
		wantAmount      string
		wantBalanceRead bool
		wantTransactor  bool
	}{
		{
			name:            "operation type lookup fails",
			amount:          "10",
			operationRepo:   &stub.OperationTypeRepository{Err: errDB},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{},
			wantErr:         errDB,
		},
		{
			name:            "operation type not found",
			amount:          "10",
			operationRepo:   &stub.OperationTypeRepository{},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{},
			wantErr:         usecase.ErrOperationTypeNotFound,
		},
		{
			name:            "operation type with unknown kind",
			amount:          "10",
			operationRepo:   &stub.OperationTypeRepository{OperationType: invalid},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{},
			wantErr:         usecase.ErrOperationTypeInvalid,
		},
		{
			name:            "account not found",
			amount:          "10",
			operationRepo:   &stub.OperationTypeRepository{OperationType: credit},
			accountRepo:     &stub.AccountRepository{FindErr: repository.ErrNotFound},
			transactionRepo: &stub.TransactionRepository{},
			wantErr:         usecase.ErrAccountNotFound,
			wantTransactor:  true,
		},
		{
			name:            "debit balance lookup fails",
			amount:          "10",
			operationRepo:   &stub.OperationTypeRepository{OperationType: debit},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{BalanceErr: errDB},
			wantErr:         errDB,
			wantBalanceRead: true,
			wantTransactor:  true,
		},
		{
			name:            "debit above balance",
			amount:          "100.01",
			operationRepo:   &stub.OperationTypeRepository{OperationType: debit},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{Balance: decimal.RequireFromString("100")},
			wantErr:         usecase.ErrNotEnoughCredit,
			wantBalanceRead: true,
			wantTransactor:  true,
		},
		{
			name:            "debit equal to balance is stored negative",
			amount:          "100",
			operationRepo:   &stub.OperationTypeRepository{OperationType: debit},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{Balance: decimal.RequireFromString("100")},
			wantAmount:      "-100",
			wantBalanceRead: true,
			wantTransactor:  true,
		},
		{
			name:            "credit is stored positive without reading the balance",
			amount:          "55.5",
			operationRepo:   &stub.OperationTypeRepository{OperationType: credit},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{},
			wantAmount:      "55.5",
			wantTransactor:  true,
		},
		{
			name:            "insert fails",
			amount:          "10",
			operationRepo:   &stub.OperationTypeRepository{OperationType: credit},
			accountRepo:     &stub.AccountRepository{Account: account},
			transactionRepo: &stub.TransactionRepository{CreateErr: errDB},
			wantErr:         errDB,
			wantTransactor:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transactor := &stub.Transactor{}
			uc := usecase.NewTransactionUsecase(
				tt.transactionRepo,
				transactor,
				usecase.NewAccountUsecase(tt.accountRepo),
				usecase.NewOperationTypeUsecase(tt.operationRepo),
			)

			got, err := uc.Create(context.Background(), &model.CreateTransactionRequest{
				AccountId:       10,
				OperationTypeId: 3,
				Amount:          decimal.RequireFromString(tt.amount),
			})

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if gotRead := tt.transactionRepo.BalanceCalls > 0; gotRead != tt.wantBalanceRead {
				t.Errorf("balance read = %v, want %v", gotRead, tt.wantBalanceRead)
			}
			if gotTx := transactor.Calls > 0; gotTx != tt.wantTransactor {
				t.Errorf("transactor used = %v, want %v", gotTx, tt.wantTransactor)
			}
			if tt.wantErr != nil {
				if got != nil {
					t.Fatalf("transaction = %v, want nil", got)
				}
				return
			}

			if got != tt.transactionRepo.Created {
				t.Fatalf("returned transaction is not the one passed to the repository")
			}
			if !got.Amount.Equal(decimal.RequireFromString(tt.wantAmount)) {
				t.Errorf("Amount = %s, want %s", got.Amount, tt.wantAmount)
			}
			if got.Account != account {
				t.Errorf("Account = %v, want the locked account", got.Account)
			}
			if got.OperationType != tt.operationRepo.OperationType {
				t.Errorf("OperationType = %v, want %v", got.OperationType, tt.operationRepo.OperationType)
			}
			if tt.accountRepo.FindForUpdateID != 10 {
				t.Errorf("account locked = %d, want 10", tt.accountRepo.FindForUpdateID)
			}
		})
	}
}
