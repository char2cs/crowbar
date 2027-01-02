package spaceargument

import (
	"encoding/json"
	"strings"
)

const maxThemeBytes = 4 << 10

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

func RequireTheme(
	theme string,
) error {
	if len(theme) > maxThemeBytes {
		return ErrThemeTooLarge
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(theme), &fields); err != nil || fields == nil {
		return ErrThemeMalformed
	}
	return nil
}
