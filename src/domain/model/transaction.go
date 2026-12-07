package model

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	AccountId uint `gorm:"not null;index"`
	// OperationTypeId is the foreign key GORM needs to map the OperationType
	// relation. Do not set it by hand: GORM fills it from OperationType.ID on
	// create. It is hidden from JSON so callers only see OperationType.
	OperationTypeId uint `gorm:"not null;index" json:"-"`
	// Belongs-to relation: AutoMigrate creates a foreign key from account_id to
	// accounts.id. RESTRICT blocks deleting an account that still has
	// transactions. It is a pointer so a transaction created without loading
	// it (nil) is not serialized as an empty account.
	Account *Account `gorm:"foreignKey:AccountId;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	// Belongs-to relation: AutoMigrate creates a foreign key from operation_type_id
	// to operation_types.id. RESTRICT blocks deleting an operation type that
	// transactions still use. It is a pointer so a transaction created without
	// loading it (nil) is not serialized as an empty operation type.
	OperationType *OperationType  `gorm:"foreignKey:OperationTypeId;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Amount        decimal.Decimal `gorm:"not null;type:numeric(15,2)"`
}

type CreateTransactionRequest struct {
	AccountId       uint64          `json:"account_id" validate:"required"`
	OperationTypeId uint64          `json:"operation_type_id" validate:"required"`
	Amount          decimal.Decimal `json:"amount" validate:"required"`
}

type ResponseTransaction struct {
	ID              uint            `json:"transaction_id"`
	AccountId       uint            `json:"account_id"`
	OperationTypeId uint            `json:"operation_type_id"`
	Amount          decimal.Decimal `json:"amount"`
}
