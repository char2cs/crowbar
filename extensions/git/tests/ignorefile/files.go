package ignorefile

import (
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
)

const ignorePathspec = ":(glob)**/.gitignore"

func (w *World) ReadFile(target string) (
	content []byte,
	err error,
) {
	if w.FileErr != nil {
		return nil, w.FileErr
	}
	text, found := w.Files[target]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	stdout string,
	err error,
) {
	call := append([]string{dir}, args...)
	if slices.Contains(args, ignorePathspec) {
		w.Discoveries = append(w.Discoveries, call)
		return w.ignoreFilesUnder(dir), w.ReadErr
	}
	w.ListCalls = append(w.ListCalls, call)
	return w.Listing, w.ListErr
}

func (w *World) ignoreFilesUnder(dir string) string {
	var listed strings.Builder
	for _, name := range slices.Sorted(maps.Keys(w.Files)) {
		rest, inside := strings.CutPrefix(name, dir+"/")
		if !inside || path.Base(rest) != ".gitignore" || slices.Contains(strings.Split(rest, "/"), ".git") {
			continue
		}
		listed.WriteString(rest + "\x00")
	}
	return listed.String()
}
