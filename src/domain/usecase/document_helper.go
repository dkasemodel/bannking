package usecase

import "strings"

const (
	CPFLength  = 11
	CNPJLength = 14
)

// normalizeDocument uppercases the value and keeps only 0-9 and A-Z,
// dropping masks and spaces, e.g. "12.abc.345/01de-35" -> "12ABC34501DE35".
func normalizeDocument(value string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'A' && r <= 'Z':
			return r
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		}
		return -1 // drop the character
	}, value)
}

// onlyDigits removes every character that is not 0-9,
// e.g. "123.456.789-09" -> "12345678909".
func onlyDigits(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1 // drop the character
	}, value)
}

// isValidCPF checks an 11-digit CPF (digits only) using its two check digits.
func isValidCPF(cpf string) bool {
	if len(cpf) != CPFLength || !isDigitsOnly(cpf) || allSameDigit(cpf) {
		return false
	}
	digits := toInts(cpf)

	// The CPF weights are a countdown: 10..2 for the first check digit, 11..2 for the second.
	for _, size := range []int{9, 10} {
		sum := 0
		for i := range size {
			sum += digits[i] * (size + 1 - i)
		}
		check := sum * 10 % 11
		if check == 10 {
			check = 0
		}
		if check != digits[size] {
			return false
		}
	}
	return true
}

// isValidCNPJ checks a CNPJ, numeric or alphanumeric (format introduced in July 2026),
// already normalized: 14 characters, no mask, uppercase.
// The first 12 characters may be 0-9 or A-Z; the last 2 are numeric check digits.
func isValidCNPJ(cnpj string) bool {
	if len(cnpj) != CNPJLength || allSameDigit(cnpj) {
		return false
	}
	for i := range 12 {
		if !isDigit(cnpj[i]) && !(cnpj[i] >= 'A' && cnpj[i] <= 'Z') {
			return false
		}
	}
	if !isDigit(cnpj[12]) || !isDigit(cnpj[13]) {
		return false
	}
	return cnpjCheckDigit(cnpj[:12]) == cnpj[12] && cnpjCheckDigit(cnpj[:13]) == cnpj[13]
}

// cnpjCheckDigit computes the modulo-11 check digit of base. Each character is
// worth its ASCII code minus 48 (digits keep their value, A=17 ... Z=42), and the
// weights run 2..9 from the rightmost character, starting again at 2 after 9.
func cnpjCheckDigit(base string) byte {
	sum, weight := 0, 2
	for i := len(base) - 1; i >= 0; i-- {
		sum += int(base[i]-'0') * weight
		if weight++; weight > 9 {
			weight = 2
		}
	}
	if remainder := sum % 11; remainder >= 2 {
		return byte('0' + 11 - remainder)
	}
	return '0'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isDigitsOnly(value string) bool {
	return onlyDigits(value) == value
}

// allSameDigit rejects sequences like 11111111111, which pass the check-digit math.
func allSameDigit(value string) bool {
	return strings.Count(value, value[:1]) == len(value)
}

func toInts(value string) []int {
	digits := make([]int, len(value))
	for i, r := range value {
		digits[i] = int(r - '0')
	}
	return digits
}
