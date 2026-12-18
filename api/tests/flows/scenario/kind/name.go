package kind

import (
	"errors"
	"fmt"
	"strings"
)

const WorkdirName = "workdir"

var ErrInvalidName = errors.New("scenario: names use letters, digits, dash and underscore")

func ValidateName(
	field string,
	name string,
) error {
	if err := RequireText(field, name); err != nil {
		return err
	}
	if strings.ContainsFunc(name, isOutsideName) {
		return fmt.Errorf("validate %s: %q: %w", field, name, ErrInvalidName)
	}
	return nil
}

func isOutsideName(
	r rune,
) bool {
	letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	digit := r >= '0' && r <= '9'
	return !letter && !digit && r != '-' && r != '_'
}
