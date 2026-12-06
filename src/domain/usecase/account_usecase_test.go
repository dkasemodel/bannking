package usecase

import (
	"errors"
	"testing"
)

func TestNormalizeDocNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{"cpf digits only", "52998224725", "52998224725", nil},
		{"cpf formatted", "529.982.247-25", "52998224725", nil},
		{"cnpj digits only", "11222333000181", "11222333000181", nil},
		{"cnpj formatted", "11.222.333/0001-81", "11222333000181", nil},
		{"spaces around", " 529 982 247 25 ", "52998224725", nil},
		{"non-ascii digits are dropped", "\u0661\u0662\u066352998224725", "52998224725", nil},
		{"cpf with wrong check digits", "529.982.247-26", "", ErrInvalidDocNumber},
		{"cnpj with wrong check digits", "11.222.333/0001-82", "", ErrInvalidDocNumber},
		{"cpf repeated digits", "111.111.111-11", "", ErrInvalidDocNumber},
		{"too short", "5299822472", "", ErrInvalidDocNumber},
		{"between sizes", "529982247250", "", ErrInvalidDocNumber},
		{"too long", "112223330001810", "", ErrInvalidDocNumber},
		{"alphanumeric cnpj", "12ABC34501DE35", "12ABC34501DE35", nil},
		{"alphanumeric cnpj formatted lowercase", "12.abc.345/01de-35", "12ABC34501DE35", nil},
		{"alphanumeric cnpj with wrong check digits", "12.ABC.345/01DE-36", "", ErrInvalidDocNumber},
		{"cpf with letters", "529.982.247-2A", "", ErrInvalidDocNumber},
		{"no digits", "abc", "", ErrInvalidDocNumber},
		{"empty", "", "", ErrInvalidDocNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeDocNumber(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
