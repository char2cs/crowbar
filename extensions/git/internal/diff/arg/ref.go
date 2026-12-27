package arg

import "strings"

const (
	missingRef   = "ref is required"
	optionRef    = "ref must not start with a dash"
	optionPrefix = "-"
)

func CheckRef(ref string) error {
	if ref == "" {
		return InvalidError{Reason: missingRef}
	}
	if strings.HasPrefix(ref, optionPrefix) {
		return InvalidError{Reason: optionRef}
	}
	return nil
}
