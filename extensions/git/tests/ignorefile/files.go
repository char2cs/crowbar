package ignorefile

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

func (w *World) ReadFile(target string) (
	content []byte,
	err error,
) {
	text, found := w.Files[target]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (w *World) ReadDir(dir string) (
	entries []listing.Entry,
	err error,
) {
	if w.ReadErr != nil {
		return nil, w.ReadErr
	}
	dirs := map[string]bool{}
	var names []string
	for name := range w.Files {
		rest, inside := strings.CutPrefix(name, dir+"/")
		if !inside {
			continue
		}
		head, _, nested := strings.Cut(rest, "/")
		if !slices.Contains(names, head) {
			names = append(names, head)
		}
		dirs[head] = dirs[head] || nested
	}
	slices.Sort(names)
	for _, name := range names {
		entries = append(entries, listing.Entry{Name: name, Dir: dirs[name]})
	}
	return entries, nil
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	stdout string,
	err error,
) {
	w.ListCalls = append(w.ListCalls, append([]string{dir}, args...))
	return w.Listing, w.ListErr
}
