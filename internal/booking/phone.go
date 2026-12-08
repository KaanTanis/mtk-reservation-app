package booking

import (
	"errors"
	"strings"
)

var ErrBadPhone = errors.New("geçersiz telefon numarası")

// NormalizePhone turns the many ways people type Turkish numbers into E.164:
//
//	0532 123 45 67 · (532) 123-4567 · +90 532 123 45 67 · 0090… → +905321234567
//
// Numbers that start with + (or 00) and are not Turkish are kept as given.
func NormalizePhone(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	plus := strings.HasPrefix(s, "+")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '(' || r == ')' || r == '.' || r == '+' || r == '/':
		default:
			return "", ErrBadPhone
		}
	}
	d := b.String()

	if !plus && strings.HasPrefix(d, "00") {
		d, plus = d[2:], true
	}
	switch {
	case plus:
		// already international
	case len(d) == 11 && d[0] == '0':
		d = "90" + d[1:]
	case len(d) == 10 && d[0] != '0':
		d = "90" + d
	default:
		return "", ErrBadPhone
	}

	if strings.HasPrefix(d, "90") && len(d) != 12 {
		return "", ErrBadPhone
	}
	if len(d) < 8 || len(d) > 15 {
		return "", ErrBadPhone
	}
	return "+" + d, nil
}
