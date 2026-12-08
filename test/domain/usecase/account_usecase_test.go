package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/dkasemodel/account/src/domain/model"
	"github.com/dkasemodel/account/src/domain/repository"
	"github.com/dkasemodel/account/src/domain/usecase"
	"github.com/dkasemodel/account/test/stub"
)

// TestAccountUsecaseCreateDocumentValidation covers the document rules
// (normalization, CPF and CNPJ check digits) through the public Create.
func TestAccountUsecaseCreateDocumentValidation(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string // empty means ErrInvalidDocNumber
	}{
		// CPF
		{"cpf digits only", "52998224725", "52998224725"},
		{"cpf formatted", "529.982.247-25", "52998224725"},
		{"cpf another valid", "11144477735", "11144477735"},
		{"cpf first check digit computes to 10 and becomes 0", "10000000108", "10000000108"},
		{"cpf spaces around", " 529 982 247 25 ", "52998224725"},
		{"cpf non-ascii digits are dropped", "١٢٣52998224725", "52998224725"},
		{"cpf wrong second check digit", "52998224726", ""},
		{"cpf wrong first check digit", "52998224715", ""},
		{"cpf formatted with wrong check digits", "529.982.247-26", ""},
		{"cpf repeated ones", "111.111.111-11", ""},
		{"cpf repeated zeros", "00000000000", ""},
		{"cpf with a letter", "529.982.247-2A", ""},
		// CNPJ
		{"cnpj digits only", "11222333000181", "11222333000181"},
		{"cnpj formatted", "11.222.333/0001-81", "11222333000181"},
		{"cnpj another valid", "11444777000161", "11444777000161"},
		{"cnpj remainder below 2 gives check digit 0", "11222333000009", "11222333000009"},
		{"cnpj wrong second check digit", "11.222.333/0001-82", ""},
		{"cnpj wrong first check digit", "11222333000171", ""},
		{"cnpj repeated digits", "11111111111111", ""},
		{"cnpj all zeros", "00000000000000", ""},
		// Alphanumeric CNPJ
		{"alphanumeric cnpj", "12ABC34501DE35", "12ABC34501DE35"},
		{"alphanumeric cnpj formatted lowercase", "12.abc.345/01de-35", "12ABC34501DE35"},
		{"alphanumeric cnpj with spaces", " 12 ABC 345 01DE 35 ", "12ABC34501DE35"},
		{"alphanumeric cnpj wrong second check digit", "12.ABC.345/01DE-36", ""},
		{"alphanumeric cnpj wrong first check digit", "12ABC34501DE45", ""},
		{"alphanumeric cnpj with letter check digit", "12ABC34501DEA5", ""},
		// Length
		{"too short", "5299822472", ""},
		{"between cpf and cnpj sizes", "529982247250", ""},
		{"13 characters", "1122233300018", ""},
		{"too long", "112223330001810", ""},
		{"symbol dropped leaves 13 characters", "12ABC345*1DE35", ""},
		{"no valid characters", "!@#", ""},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stub.AccountRepository{}
			got, err := usecase.NewAccountUsecase(repo).Create(context.Background(), &model.CreateAccountRequest{DocNumber: tt.input})

			if tt.want == "" {
				if !errors.Is(err, usecase.ErrInvalidDocNumber) || got != nil {
					t.Fatalf("got %v, %v; want nil, ErrInvalidDocNumber", got, err)
				}
				if repo.Created != nil {
					t.Errorf("invalid document reached the repository")
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if got.DocNumber != tt.want {
				t.Errorf("DocNumber = %q, want %q", got.DocNumber, tt.want)
			}
		})
	}
}

func TestAccountUsecaseCreate(t *testing.T) {
	tests := []struct {
		name    string
		repo    *stub.AccountRepository
		wantErr error
	}{
		{"exists check fails", &stub.AccountRepository{ExistsErr: errDB}, errDB},
		{"document already used", &stub.AccountRepository{Exists: true}, usecase.ErrDocNumberAlreadyExists},
		{"insert fails", &stub.AccountRepository{CreateErr: errDB}, errDB},
		{"created", &stub.AccountRepository{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := usecase.NewAccountUsecase(tt.repo).Create(context.Background(), &model.CreateAccountRequest{DocNumber: "529.982.247-25"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if got != nil {
					t.Fatalf("account = %v, want nil", got)
				}
				return
			}
			if got != tt.repo.Created {
				t.Errorf("returned account is not the one passed to the repository")
			}
			if got.ID != stub.CreatedAccountID {
				t.Errorf("ID = %d, want %d", got.ID, stub.CreatedAccountID)
			}
		})
	}
}

func TestAccountUsecaseGetById(t *testing.T) {
	found := &model.Account{DocNumber: "52998224725"}

	lookups := []struct {
		name   string
		get    func(*usecase.AccountUsecase, uint) (*model.Account, error)
		gotKey func(*stub.AccountRepository) uint
	}{
		{"GetById",
			func(uc *usecase.AccountUsecase, id uint) (*model.Account, error) {
				return uc.GetById(context.Background(), id)
			},
			func(r *stub.AccountRepository) uint { return r.FindID }},
		{"GetByIdForUpdate",
			func(uc *usecase.AccountUsecase, id uint) (*model.Account, error) {
				return uc.GetByIdForUpdate(context.Background(), id)
			},
			func(r *stub.AccountRepository) uint { return r.FindForUpdateID }},
	}

	tests := []struct {
		name    string
		repo    func() *stub.AccountRepository
		want    *model.Account
		wantErr error
	}{
		{"found", func() *stub.AccountRepository { return &stub.AccountRepository{Account: found} }, found, nil},
		{"not found", func() *stub.AccountRepository { return &stub.AccountRepository{FindErr: repository.ErrNotFound} }, nil, usecase.ErrAccountNotFound},
		{"repository error", func() *stub.AccountRepository { return &stub.AccountRepository{FindErr: errDB} }, nil, errDB},
	}

	for _, lookup := range lookups {
		for _, tt := range tests {
			t.Run(lookup.name+" "+tt.name, func(t *testing.T) {
				repo := tt.repo()
				got, err := lookup.get(usecase.NewAccountUsecase(repo), 7)
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				if got != tt.want {
					t.Fatalf("account = %v, want %v", got, tt.want)
				}
				if id := lookup.gotKey(repo); id != 7 {
					t.Errorf("repository got id %d, want 7", id)
				}
			})
		}
	}
}
