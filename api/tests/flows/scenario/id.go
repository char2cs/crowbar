package scenario

import (
	"errors"
	"fmt"
	"strings"
)

const (
	idPrefix      = "UF"
	idSeparator   = "-"
	idPartCount   = 3
	idAreaIndex   = 1
	idNumberIndex = 2
	idNumberWidth = 2
)

var ErrInvalidID = errors.New("scenario: invalid id")

type ID string

func (i ID) Area() string {
	parts := strings.Split(string(i), idSeparator)
	if len(parts) != idPartCount {
		return ""
	}
	return parts[idAreaIndex]
}

func (i ID) Validate() error {
	parts := strings.Split(string(i), idSeparator)
	if len(parts) != idPartCount || parts[0] != idPrefix {
		return fmt.Errorf("validate id: %q: %w", string(i), ErrInvalidID)
	}
	areaValid := isUpperLetters(parts[idAreaIndex])
	numberValid := isDigits(parts[idNumberIndex], idNumberWidth)
	if !areaValid || !numberValid {
		return fmt.Errorf("validate id: %q: %w", string(i), ErrInvalidID)
	}
	return nil
}

func isUpperLetters(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func isDigits(
	text string,
	width int,
) bool {
	if len(text) != width {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
