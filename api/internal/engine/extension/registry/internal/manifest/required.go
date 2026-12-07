package manifest

import (
	"slices"
	"strings"
)

type required struct {
	key   string
	value string
}

func requireFields(fields ...required) error {
	for _, field := range fields {
		if strings.TrimSpace(field.value) == "" {
			return reject(field.key, reasonRequired)
		}
	}
	return nil
}

func requireOneOf(
	key string,
	value string,
	allowed ...string,
) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	return rejectf(key, reasonOneOf, strings.Join(allowed, " | "))
}
