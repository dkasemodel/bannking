package controller_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/dkasemodel/account/src/application/controller"
	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/src/infra/shared/logging"
	"github.com/dkasemodel/account/test/stub"
	"github.com/shopspring/decimal"
)

var errDB = errors.New("boom")

// TestMain initializes the package logger, which main normally does.
func TestMain(m *testing.M) {
	logging.Initialize()
	os.Exit(m.Run())
}

func serve(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	return rec
}

func accountRoutes(repo *stub.AccountRepository) http.Handler {
	return controller.NewAccountController(usecase.NewAccountUsecase(repo)).Routes()
}

func TestAccountControllerCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		repo       *stub.AccountRepository
		wantStatus int
		wantBody   string
	}{
		{"malformed json", `{`, &stub.AccountRepository{}, http.StatusBadRequest, "invalid document number"},
		{"missing document", `{}`, &stub.AccountRepository{}, http.StatusBadRequest, "invalid document number"},
		{"invalid document", `{"document_number":"123"}`, &stub.AccountRepository{}, http.StatusBadRequest, usecase.ErrInvalidDocNumber.Error()},
		{"duplicated document", `{"document_number":"52998224725"}`, &stub.AccountRepository{Exists: true}, http.StatusBadRequest, usecase.ErrDocNumberAlreadyExists.Error()},
		{"unexpected error", `{"document_number":"52998224725"}`, &stub.AccountRepository{ExistsErr: errDB}, http.StatusInternalServerError, "boom"},
		{"created", `{"document_number":"529.982.247-25"}`, &stub.AccountRepository{}, http.StatusCreated, `"document_number":"52998224725"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(accountRoutes(tt.repo), http.MethodPost, "/", tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantStatus == http.StatusCreated {
				if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", ct)
				}
				if loc, want := rec.Header().Get("Location"), fmt.Sprintf("/accounts/%d", stub.CreatedAccountID); loc != want {
					t.Errorf("Location = %q, want %q", loc, want)
				}
				if tt.repo.Created == nil {
					t.Errorf("account was not stored")
				}
			} else if tt.repo.Created != nil {
				t.Errorf("account stored on a failed request")
			} else if loc := rec.Header().Get("Location"); loc != "" {
				t.Errorf("Location = %q on a failed request, want none", loc)
			}
		})
	}
}

func TestAccountControllerGet(t *testing.T) {
	found := &model.Account{DocNumber: "52998224725"}
	found.ID = 5

	tests := []struct {
		name       string
		path       string
		repo       *stub.AccountRepository
		wantStatus int
		wantBody   string
	}{
		{"non numeric id", "/abc", &stub.AccountRepository{}, http.StatusBadRequest, "invalid account id"},
		{"negative id", "/-1", &stub.AccountRepository{}, http.StatusBadRequest, "invalid account id"},
		{"not found", "/5", &stub.AccountRepository{FindErr: repository.ErrNotFound}, http.StatusNoContent, ""},
		{"unexpected error", "/5", &stub.AccountRepository{FindErr: errDB}, http.StatusInternalServerError, "boom"},
		{"found", "/5", &stub.AccountRepository{Account: found}, http.StatusOK, `{"account_id":5,"document_number":"52998224725"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(accountRoutes(tt.repo), http.MethodGet, tt.path, "")

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantStatus == http.StatusOK {
				if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", ct)
				}
				if tt.repo.FindID != 5 {
					t.Errorf("repository got id %d, want 5", tt.repo.FindID)
				}
			}
		})
	}
}

func TestTransactionControllerCreate(t *testing.T) {
	credit := &model.OperationType{Description: "Credit Voucher", Type: model.OperationKindCredit}
	debit := &model.OperationType{Description: "Withdrawal", Type: model.OperationKindDebit}
	debit.ID = 4
	account := &model.Account{DocNumber: "52998224725"}
	account.ID = 1
	validBody := `{"account_id":1,"operation_type_id":3,"amount":30.25}`

	tests := []struct {
		name            string
		body            string
		operationRepo   *stub.OperationTypeRepository
		accountRepo     *stub.AccountRepository
		transactionRepo *stub.TransactionRepository
		wantStatus      int
		wantBody        string
	}{
		{"malformed json", `{`,
			&stub.OperationTypeRepository{}, &stub.AccountRepository{}, &stub.TransactionRepository{},
			http.StatusBadRequest, "invalid body"},
		{"account not found", validBody,
			&stub.OperationTypeRepository{OperationType: credit}, &stub.AccountRepository{FindErr: repository.ErrNotFound}, &stub.TransactionRepository{},
			http.StatusBadRequest, usecase.ErrAccountNotFound.Error()},
		{"operation type not found", validBody,
			&stub.OperationTypeRepository{}, &stub.AccountRepository{Account: account}, &stub.TransactionRepository{},
			http.StatusBadRequest, usecase.ErrOperationTypeNotFound.Error()},
		{"not enough credit", validBody,
			&stub.OperationTypeRepository{OperationType: debit}, &stub.AccountRepository{Account: account}, &stub.TransactionRepository{},
			http.StatusUnprocessableEntity, usecase.ErrNotEnoughCredit.Error()},
		{"unexpected error", validBody,
			&stub.OperationTypeRepository{OperationType: credit}, &stub.AccountRepository{Account: account}, &stub.TransactionRepository{CreateErr: errDB},
			http.StatusInternalServerError, "boom"},
		{"created", validBody,
			&stub.OperationTypeRepository{OperationType: debit}, &stub.AccountRepository{Account: account}, &stub.TransactionRepository{Balance: decimal.NewFromInt(50)},
			http.StatusCreated, `{"transaction_id":7,"account_id":1,"operation_type_id":4,"amount":-30.25}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := usecase.NewTransactionUsecase(
				tt.transactionRepo,
				&stub.Transactor{},
				usecase.NewAccountUsecase(tt.accountRepo),
				usecase.NewOperationTypeUsecase(tt.operationRepo),
			)
			rec := serve(controller.NewTransactionController(uc).Routes(), http.MethodPost, "/", tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantStatus == http.StatusCreated {
				if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", ct)
				}
				var got map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("response is not JSON: %v", err)
				}
				if _, leaked := got["OperationTypeId"]; leaked {
					t.Errorf("OperationTypeId must be hidden from JSON")
				}
				if tt.accountRepo.FindForUpdateID != 1 {
					t.Errorf("account locked = %d, want 1", tt.accountRepo.FindForUpdateID)
				}
			}
		})
	}
}
