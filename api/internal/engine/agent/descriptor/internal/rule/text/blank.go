package text

import (
	"slices"
)

func AnyBlank(values ...string) bool {
	return slices.Contains(values, "")
}

func AllBlank(values ...string) bool {
	for _, value := range values {
		if value != "" {
			return false
		}
	}
	return true
}
