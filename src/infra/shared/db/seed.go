package db

import (
	"github.com/dkasemodel/account/src/domain/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// defaultOperationTypes returns the operation types from the tech case.
// IDs are fixed because clients send them as operation_type_id in POST /transactions.
// It builds a new slice on each call because Create writes timestamps into it.
func defaultOperationTypes() []model.OperationType {
	return []model.OperationType{
		{Model: gorm.Model{ID: 1}, Description: "Normal Purchase", Type: model.OperationKindDebit},
		{Model: gorm.Model{ID: 2}, Description: "Purchase with installments", Type: model.OperationKindDebit},
		{Model: gorm.Model{ID: 3}, Description: "Withdrawal", Type: model.OperationKindDebit},
		{Model: gorm.Model{ID: 4}, Description: "Credit Voucher", Type: model.OperationKindCredit},
	}
}

// seedOperationTypes inserts the default operation types, or updates them when
// they already exist, so it is safe to run on every startup.
func seedOperationTypes(db *gorm.DB) error {
	operationTypes := defaultOperationTypes()

	return db.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			// deleted_at is included so a soft-deleted default type is restored.
			DoUpdates: clause.AssignmentColumns([]string{"description", "type", "updated_at", "deleted_at"}),
		}).Create(&operationTypes).Error
		if err != nil {
			return err
		}

		// Explicit IDs don't move the Postgres sequence: without this, the next
		// insert without an ID would get id=1 and fail with a duplicate key.
		return tx.Exec(`SELECT setval(pg_get_serial_sequence('operation_types', 'id'),
			(SELECT MAX(id) FROM operation_types))`).Error
	})
}
