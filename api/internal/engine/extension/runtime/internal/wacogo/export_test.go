package wacogo

import "strings"

func AllowedWASIImports() (names []string) {
	for _, name := range versionedWASIImports() {
		unversioned, _, _ := strings.Cut(name, versionSeparator)
		names = append(names, unversioned)
	}
	return names
}
