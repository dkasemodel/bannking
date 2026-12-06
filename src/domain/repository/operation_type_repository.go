package repository

import (
	"context"

	"github.com/dkasemodel/account/src/domain/model"
)

type OperationTypeRepository interface {
	// GetById returns nil, nil when the operation type does not exist.
	GetById(ctx context.Context, id uint) (*model.OperationType, error)
}
