package contract

import (
	"errors"
	"fmt"
)

var (
	ErrMissingField  = errors.New("script: missing field")
	ErrNegativeCount = errors.New("script: count must not be negative")
)

func RequireText(
	field string,
	value string,
) error {
	if value == "" {
		return fmt.Errorf("require %s: %w", field, ErrMissingField)
	}
	return nil
}

func RequireNonNegative(
	field string,
	value int,
) error {
	if value < 0 {
		return fmt.Errorf("require %s: %w", field, ErrNegativeCount)
	}
	return nil
}
