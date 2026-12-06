package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/shared/logging"
)

// fakeAccountRepository returns a fixed result from FindByID.
type fakeAccountRepository struct {
	repository.AccountRepository
	account *model.Account
	err     error
}

func (f *fakeAccountRepository) FindByID(ctx context.Context, id uint) (*model.Account, error) {
	return f.account, f.err
}

func TestAccountUsecaseGetById(t *testing.T) {
	// The usecase logs through the package logger, which main normally initializes.
	logging.Initialize()

	found := &model.Account{DocNumber: "52998224725"}
	dbErr := errors.New("connection refused")

	tests := []struct {
		name    string
		repo    *fakeAccountRepository
		want    *model.Account
		wantErr error
	}{
		{"found", &fakeAccountRepository{account: found}, found, nil},
		{"not found", &fakeAccountRepository{err: repository.ErrNotFound}, nil, ErrAccountNotFound},
		{"repository error", &fakeAccountRepository{err: dbErr}, nil, dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAccountUsecase(tt.repo).GetById(context.Background(), 1)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("account = %v, want %v", got, tt.want)
			}
		})
	}
}
