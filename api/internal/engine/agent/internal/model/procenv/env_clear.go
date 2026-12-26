package procenv

import (
	"slices"
	"strings"
)

func ClearEnv(
	environ []string,
	names []string,
) []string {
	copied := append([]string{}, environ...)
	if len(names) == 0 {
		return copied
	}
	return slices.DeleteFunc(copied, func(entry string) bool {
		return slices.Contains(names, envName(entry))
	})
}

func envName(
	entry string,
) string {
	name, _, _ := strings.Cut(entry, "=")
	return name
}
