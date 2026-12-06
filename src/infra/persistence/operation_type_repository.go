package persistence

import (
	"context"
	"errors"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/infra/persistence/generated"
	"gorm.io/gorm"
)

type operationTypeRepository struct {
	db *gorm.DB
}

var _ repository.OperationTypeRepository = (*operationTypeRepository)(nil)

func NewOperationTypeRepository(db *gorm.DB) repository.OperationTypeRepository {
	return &operationTypeRepository{db: db}
}

func (r *operationTypeRepository) GetById(ctx context.Context, id uint) (*model.OperationType, error) {
	operationType, err := gorm.G[model.OperationType](dbFrom(ctx, r.db)).
		Where(generated.OperationType.ID.Eq(id)).
		Take(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &operationType, nil
}
