package model_test

import (
	"encoding/json"
	"testing"

	"github.com/dkasemodel/account/src/infra/shared/model"
)

func TestNewResponseError(t *testing.T) {
	tests := []struct {
		name    string
		message string
	}{
		{name: "message", message: "account not found"},
		{name: "empty message", message: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := model.NewResponseError(&tt.message)

			if got.Error != tt.message {
				t.Errorf("Error = %q, want %q", got.Error, tt.message)
			}
		})
	}
}

func TestResponseErrorJSON(t *testing.T) {
	message := "invalid document"

	body, err := json.Marshal(model.NewResponseError(&message))
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	if want := `{"message":"invalid document"}`; string(body) != want {
		t.Errorf("JSON = %s, want %s", body, want)
	}
}
