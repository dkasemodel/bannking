package usecase

import (
	"context"
	"errors"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/shared/logging"
)

var ErrOperationTypeNotFound = errors.New("operation type not found")

type IOperationTypeUsecase interface {
	GetById(ctx context.Context, id uint) (*model.OperationType, error)
}

type OperationTypeUsecase struct {
	repo repository.OperationTypeRepository
}

func NewOperationTypeUsecase(repo repository.OperationTypeRepository) *OperationTypeUsecase {
	logging.Debug("creating operation_type_usecase...")
	return &OperationTypeUsecase{repo: repo}
}

// GetById returns the operation type, or ErrOperationTypeNotFound when it does not exist.
func (uc *OperationTypeUsecase) GetById(ctx context.Context, id uint) (*model.OperationType, error) {
	operationType, err := uc.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	if operationType == nil {
		return nil, ErrOperationTypeNotFound
	}
	return operationType, nil
}
