package refuse

import (
	"slices"
	"strings"
)

type Required struct {
	Key   string
	Value string
}

func Fields(fields ...Required) error {
	for _, field := range fields {
		if strings.TrimSpace(field.Value) == "" {
			return Reject(field.Key, reasonRequired)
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

func Names(
	key string,
	names []string,
	allowed ...string,
) error {
	for _, name := range names {
		if !slices.Contains(allowed, name) {
			return OneOf(key, name, allowed...)
		}
	}
	return Duplicate(key, names)
}

func Missing(key string) error {
	return Reject(key, reasonRequired)
}
