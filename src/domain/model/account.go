package model

import "gorm.io/gorm"

type Account struct {
	gorm.Model
	// Partial unique index: only accounts that are not soft-deleted must have
	// a unique document number, so a deleted account's number can be reused.
	DocNumber string `gorm:"not null;size:14;uniqueIndex:ux_accounts_doc_number_active,where:deleted_at IS NULL"`
}

type CreateAccountRequest struct {
	DocNumber string `json:"document_number" validate:"required"`
}

type ResponseAccount struct {
	ID        uint   `json:"account_id"`
	DocNumber string `json:"document_number"`
}
