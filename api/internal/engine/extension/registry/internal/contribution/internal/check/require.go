package check

import (
	"slices"
	"strings"
)

const (
	KeyContrib     = "contributes"
	reasonRequired = "is required"
	reasonOneOf    = "must be one of %s"
	reasonDup      = "%q is declared twice"
	reasonToken    = "must be letters, digits, dot, dash or underscore"
	reasonUnknown  = "refers to %q, which is not declared"
)

func Fields(fields ...Field) error {
	for _, item := range fields {
		if strings.TrimSpace(item.Value) == "" {
			return Reject(item.Key, reasonRequired)
		}
	}
	return nil
}

func OneOf(
	key string,
	value string,
	allowed ...string,
) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	return Rejectf(key, reasonOneOf, strings.Join(allowed, " | "))
}

func Token(
	key string,
	value string,
) error {
	if value != "" && !strings.ContainsFunc(value, isOutsideToken) {
		return nil
	}
	return Reject(key, reasonToken)
}

func isOutsideToken(r rune) bool {
	letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	digit := r >= '0' && r <= '9'
	return !letter && !digit && !strings.ContainsRune(".-_", r)
}

func Declared(
	key string,
	value string,
	declared []string,
) error {
	if value == "" || slices.Contains(declared, value) {
		return nil
	}
	return Rejectf(key, reasonUnknown, value)
}

func Places(
	key string,
	places []string,
	allowed ...string,
) error {
	if len(places) == 0 {
		return Reject(key, reasonRequired)
	}
	return Names(key, places, allowed...)
}
