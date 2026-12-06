package domain

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type ExtensionID string

func NewExtensionID(
	raw string,
) (
	ExtensionID,
	error,
) {
	if !validExtensionID(raw) {
		return "", problem.New(
			problem.InvalidArgument,
			fmt.Sprintf("extension id %q must be lowercase letters, digits and hyphens, starting with a letter", raw),
		)
	}
	return ExtensionID(raw), nil
}

func (e ExtensionID) String() string { return string(e) }

func validExtensionID(
	raw string,
) bool {
	if raw == "" || !isLowerLetter(rune(raw[0])) {
		return false
	}
	return !strings.ContainsFunc(raw[1:], notIDRune)
}

func isLowerLetter(
	r rune,
) bool {
	return r >= 'a' && r <= 'z'
}

func isDigit(
	r rune,
) bool {
	return r >= '0' && r <= '9'
}

func notIDRune(
	r rune,
) bool {
	return !isLowerLetter(r) && !isDigit(r) && r != '-'
}
