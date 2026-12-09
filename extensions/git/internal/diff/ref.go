package diff

import "strings"

const (
	missingRef = "ref is required"
	optionRef  = "ref must not start with a dash"
)

func checkRef(ref string) error {
	if ref == "" {
		return InvalidError{Reason: missingRef}
	}
	if strings.HasPrefix(ref, optionPrefix) {
		return InvalidError{Reason: optionRef}
	}
	return nil
}
