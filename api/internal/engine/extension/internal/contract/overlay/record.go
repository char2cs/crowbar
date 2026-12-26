package overlay

import (
	"maps"
	"slices"
	"strings"
)

type record struct {
	value    []byte
	revision uint64
	deleted  bool
	stored   int
}

func merged(
	stored []string,
	prefix string,
	held map[string]record,
) []string {
	listed := make(map[string]struct{}, len(stored))
	for _, key := range stored {
		listed[key] = struct{}{}
	}
	for key, current := range held {
		if current.deleted {
			delete(listed, key)
			continue
		}
		if strings.HasPrefix(key, prefix) {
			listed[key] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(listed))
}

func growth(
	held map[string]record,
) (
	grown int,
) {
	for _, current := range held {
		grown += len(current.value) - current.stored
	}
	return grown
}
