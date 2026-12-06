package model

import "gorm.io/gorm"

// OperationKind tells whether an operation type adds to (credit) or
// subtracts from (debit) the account balance.
type OperationKind string

const (
	OperationKindCredit OperationKind = "credit"
	OperationKindDebit  OperationKind = "debit"
)

// IsValid reports whether k is one of the allowed kinds.
func (k OperationKind) IsValid() bool {
	return k == OperationKindCredit || k == OperationKindDebit
}

type OperationType struct {
	gorm.Model
	Description string `gorm:"not null"`
	// The CHECK constraint enforces the enum values in the database too.
	Type OperationKind `gorm:"type:varchar(6);not null;check:chk_operation_types_type,type IN ('credit','debit')"`
}
