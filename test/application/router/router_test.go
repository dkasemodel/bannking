package router_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/dkasemodel/account/src/application/router"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"gorm.io/gorm"
)

func TestMain(m *testing.M) {
	logging.Initialize()
	os.Exit(m.Run())
}

// TestNewMountsRoutes checks the wiring with requests that controllers
// reject before reaching the database, so no connection is needed.
func TestNewMountsRoutes(t *testing.T) {
	handler := router.New(&gorm.DB{})

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"get account with invalid id", http.MethodGet, "/accounts/abc", "", http.StatusBadRequest},
		{"create account without document", http.MethodPost, "/accounts", `{}`, http.StatusBadRequest},
		{"create transaction with malformed body", http.MethodPost, "/transactions", `{`, http.StatusBadRequest},
		{"unknown route", http.MethodGet, "/unknown", "", http.StatusNotFound},
		{"unsupported method", http.MethodDelete, "/transactions", "", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.wantStatus {
				t.Errorf("%s %s status = %d, want %d", tt.method, tt.path, rec.Code, tt.wantStatus)
			}
		})
	}
}
