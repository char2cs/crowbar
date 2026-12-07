package process

import (
	"path/filepath"
	"slices"
	"strings"
)

const (
	pathName      = "PATH"
	crowbarPrefix = "CROWBAR_"
	pairSeparator = "="
	pathListSep   = string(filepath.ListSeparator)
)

func environment(
	base []string,
	passed []string,
	programDir string,
) (
	env []string,
) {
	inherited := ""
	for _, entry := range base {
		name, value, _ := strings.Cut(entry, pairSeparator)
		if name == pathName {
			inherited = value
			continue
		}
		if !strings.HasPrefix(name, crowbarPrefix) && !overridden(name, passed) {
			env = append(env, entry)
		}
	}
	env = append(env, passed...)
	return append(env, pathName+pairSeparator+searchPath(inherited, programDir))
}

func overridden(
	name string,
	passed []string,
) (
	found bool,
) {
	return slices.ContainsFunc(passed, func(entry string) bool {
		passedName, _, _ := strings.Cut(entry, pairSeparator)
		return passedName == name
	})
}

func searchPath(
	inherited string,
	programDir string,
) (
	path string,
) {
	dirs := filepath.SplitList(inherited)
	if programDir == "" || slices.Contains(dirs, programDir) {
		return inherited
	}
	return strings.Join(append([]string{programDir}, dirs...), pathListSep)
}
