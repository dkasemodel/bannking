package model_test

import (
	"testing"

	"github.com/dkasemodel/account/src/domain/model"
)

func TestOperationKindIsValid(t *testing.T) {
	tests := map[model.OperationKind]bool{
		model.OperationKindCredit: true,
		model.OperationKindDebit:  true,
		"":                        false,
		"Credit":                  false,
		"refund":                  false,
	}
	for kind, want := range tests {
		if got := kind.IsValid(); got != want {
			t.Errorf("OperationKind(%q).IsValid() = %v, want %v", kind, got, want)
		}
	}
}
