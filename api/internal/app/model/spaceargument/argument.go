package spaceargument

import (
	"strings"
)

func RequireID(
	id string,
) error {
	if strings.TrimSpace(id) == "" {
		return ErrIDEmpty
	}
	return nil
}

func RequireName(
	name string,
) (
	trimmed string,
	err error,
) {
	trimmed = strings.TrimSpace(name)
	if trimmed == "" {
		return "", ErrNameEmpty
	}
	return trimmed, nil
}
