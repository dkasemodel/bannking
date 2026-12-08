package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/test/stub"
)

func TestOperationTypeUsecaseGetById(t *testing.T) {
	found := &model.OperationType{Description: "Withdrawal", Type: model.OperationKindDebit}

	tests := []struct {
		name    string
		repo    *stub.OperationTypeRepository
		want    *model.OperationType
		wantErr error
	}{
		{"found", &stub.OperationTypeRepository{OperationType: found}, found, nil},
		{"not found", &stub.OperationTypeRepository{}, nil, usecase.ErrOperationTypeNotFound},
		{"repository error", &stub.OperationTypeRepository{Err: errDB}, nil, errDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := usecase.NewOperationTypeUsecase(tt.repo).GetById(context.Background(), 3)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("operation type = %v, want %v", got, tt.want)
			}
		})
	}
}
