// Package isbn validates ISBN-10 numbers and calculates their check digits.
package isbn

// Clean removes spaces and hyphens from s.
func Clean(s string) string {
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '-' {
			result = append(result, s[i])
		}
	}
	return string(result)
}

// CheckDigit returns the check character for nine digits, or false for invalid input.
func CheckDigit(first9 string) (byte, bool) {
	return checkDigit(Clean(first9))
}

func checkDigit(digits string) (byte, bool) {
	if len(digits) != 9 {
		return 0, false
	}

	sum := 0
	for i := 0; i < 9; i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
		sum += (10 - i) * int(digits[i]-'0')
	}

	check := (11 - sum%11) % 11
	if check == 10 {
		return 'X', true
	}
	return '0' + byte(check), true
}

// Valid10 reports whether s is a valid ISBN-10, accepting X or x as the last digit.
func Valid10(s string) bool {
	s = Clean(s)
	if len(s) != 10 {
		return false
	}
	check, ok := checkDigit(s[:9])
	return ok && (s[9] == check || (check == 'X' && s[9] == 'x'))
}
