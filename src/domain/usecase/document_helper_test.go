package usecase

import "testing"

func TestOnlyDigits(t *testing.T) {
	tests := map[string]string{
		"529.982.247-25":     "52998224725",
		"11.222.333/0001-81": "11222333000181",
		" 529 982 247 25 ":   "52998224725",
		"abc":                "",
		"":                   "",
	}
	for input, want := range tests {
		if got := onlyDigits(input); got != want {
			t.Errorf("onlyDigits(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeDocument(t *testing.T) {
	tests := map[string]string{
		"529.982.247-25":       "52998224725",
		"11.222.333/0001-81":   "11222333000181",
		"12.ABC.345/01DE-35":   "12ABC34501DE35",
		"12.abc.345/01de-35":   "12ABC34501DE35",
		" 12 ABC 345 01DE 35 ": "12ABC34501DE35",
		"\u0661\u0662\u06631":  "1",
		"":                     "",
	}
	for input, want := range tests {
		if got := normalizeDocument(input); got != want {
			t.Errorf("normalizeDocument(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestIsValidCPF(t *testing.T) {
	tests := []struct {
		cpf  string
		want bool
	}{
		{"52998224725", true},
		{"11144477735", true},
		{"52998224726", false},    // wrong second check digit
		{"52998224715", false},    // wrong first check digit
		{"11111111111", false},    // repeated digits
		{"00000000000", false},    // repeated digits
		{"5299822472", false},     // 10 digits
		{"529982247250", false},   // 12 digits
		{"529.982.247-25", false}, // must be digits only
		{"", false},
	}
	for _, tt := range tests {
		if got := isValidCPF(tt.cpf); got != tt.want {
			t.Errorf("isValidCPF(%q) = %v, want %v", tt.cpf, got, tt.want)
		}
	}
}

func TestIsValidCNPJ(t *testing.T) {
	tests := []struct {
		cnpj string
		want bool
	}{
		{"11222333000181", true},
		{"11444777000161", true},
		{"11222333000182", false},     // wrong second check digit
		{"11222333000171", false},     // wrong first check digit
		{"11111111111111", false},     // repeated digits
		{"1122233300018", false},      // 13 digits
		{"112223330001810", false},    // 15 digits
		{"11.222.333/0001-81", false}, // must be normalized (no mask)
		{"12ABC34501DE35", true},      // Receita Federal's alphanumeric example
		{"12ABC34501DE36", false},     // wrong second check digit
		{"12ABC34501DE45", false},     // wrong first check digit
		{"12abc34501de35", false},     // must be normalized (uppercase)
		{"12ABC34501DEA5", false},     // check digits must be numeric
		{"12ABC345*1DE35", false},     // only 0-9 and A-Z in the base
		{"00000000000000", false},     // all zeros passes the checksum
		{"", false},
	}
	for _, tt := range tests {
		if got := isValidCNPJ(tt.cnpj); got != tt.want {
			t.Errorf("isValidCNPJ(%q) = %v, want %v", tt.cnpj, got, tt.want)
		}
	}
}
