package safepath

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func Locate(
	path string,
	roots []string,
) (
	hits []int,
	rel string,
) {
	return locateUp(filepath.Clean(path), statAll(roots), nil)
}

func locateUp(
	dir string,
	infos []os.FileInfo,
	below []string,
) (
	[]int,
	string,
) {
	if found := sameAs(dir, infos); len(found) > 0 {
		return found, spell(dir, below)
	}
	parent := filepath.Dir(dir)
	if parent == dir {
		return nil, ""
	}
	return locateUp(parent, infos, slices.Concat([]string{filepath.Base(dir)}, below))
}

func statAll(
	paths []string,
) (infos []os.FileInfo) {
	infos = make([]os.FileInfo, len(paths))
	for i, p := range paths {
		infos[i] = statOrNil(p)
	}
	return infos
}

func statOrNil(
	path string,
) os.FileInfo {
	if info, err := os.Stat(path); err == nil {
		return info
	}
	return nil
}

func sameAs(
	dir string,
	infos []os.FileInfo,
) (hits []int) {
	fi := statOrNil(dir)
	if fi == nil {
		return nil
	}
	for i, info := range infos {
		if info != nil && os.SameFile(fi, info) {
			hits = append(hits, i)
		}
	}
	return hits
}

func spell(
	dir string,
	names []string,
) string {
	spelled := make([]string, len(names))
	for i, name := range names {
		spelled[i] = entryName(dir, name)
		dir = filepath.Join(dir, spelled[i])
	}
	return filepath.Join(spelled...)
}

func entryName(
	dir string,
	name string,
) string {
	want, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		return name
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return name
	}
	if slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == name }) {
		return name
	}
	foldsToName := func(e os.DirEntry) bool { return strings.EqualFold(e.Name(), name) }
	if spelled, found := sameEntryIn(dir, entries, want, foldsToName); found {
		return spelled
	}
	anyEntry := func(os.DirEntry) bool { return true }
	if spelled, found := sameEntryIn(dir, entries, want, anyEntry); found {
		return spelled
	}
	return name
}

func sameEntryIn(
	dir string,
	entries []os.DirEntry,
	want os.FileInfo,
	matches func(os.DirEntry) bool,
) (
	string,
	bool,
) {
	i := slices.IndexFunc(entries, func(e os.DirEntry) bool {
		return matches(e) && sameEntry(filepath.Join(dir, e.Name()), want)
	})
	if i < 0 {
		return "", false
	}
	return entries[i].Name(), true
}

func sameEntry(
	path string,
	want os.FileInfo,
) bool {
	got, err := os.Lstat(path)
	return err == nil && os.SameFile(got, want)
}
