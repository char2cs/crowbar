package procenv

import (
	"slices"
	"strings"
)

func ReplaceEnv(
	environ []string,
	name string,
	value string,
) []string {
	prefix := name + "="
	kept := slices.DeleteFunc(slices.Clone(environ), func(entry string) bool {
		return strings.HasPrefix(entry, prefix)
	})
	return append(kept, prefix+value)
}
