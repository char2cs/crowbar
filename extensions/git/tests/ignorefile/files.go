package ignorefile

import (
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
)

const (
	ignorePathspec = ":(glob)**/.gitignore"
	recurseFlag    = "--recurse-submodules"
	modulesFile    = ".gitmodules"
	selfIgnore     = "*\n"
	gitPathFlag    = "--git-path"
)

var errNotDirectory = errors.New("not a directory")

func (w *World) ReadFile(target string) (
	content []byte,
	err error,
) {
	if w.FileErr != nil {
		return nil, w.FileErr
	}
	if w.behindAFile(target) {
		return nil, errNotDirectory
	}
	text, found := w.Files[target]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (w *World) behindAFile(target string) bool {
	for parent := path.Dir(target); parent != path.Dir(parent); parent = path.Dir(parent) {
		if _, file := w.Files[parent]; file {
			return true
		}
	}
	return false
}

func (w *World) Exists(target string) (
	exists bool,
	err error,
) {
	for name := range w.Files {
		if name == target || strings.HasPrefix(name, target+"/") {
			return true, w.FileErr
		}
	}
	return false, w.FileErr
}

func (w *World) Run(
	dir string,
	args ...string,
) (
	stdout string,
	err error,
) {
	call := append([]string{dir}, args...)
	if slices.Contains(args, gitPathFlag) {
		return w.GitPath + "\n", w.ReadErr
	}
	if slices.Contains(args, ignorePathspec) {
		w.Discoveries = append(w.Discoveries, call)
		if slices.Contains(args, recurseFlag) {
			return w.Submodules, w.ReadErr
		}
		return w.ignoreFilesUnder(dir), w.ReadErr
	}
	w.ListCalls = append(w.ListCalls, call)
	return w.Listing, w.ListErr
}

func (w *World) ignoreFilesUnder(dir string) string {
	var listed strings.Builder
	for _, name := range slices.Sorted(maps.Keys(w.Files)) {
		rest, inside := strings.CutPrefix(name, dir+"/")
		listable := path.Base(rest) == ".gitignore" || rest == modulesFile
		hidden := w.Files[name] == selfIgnore || slices.Contains(strings.Split(rest, "/"), ".git")
		unlisted := !inside || !listable
		if unlisted || hidden {
			continue
		}
		listed.WriteString(rest + "\x00")
	}
	return listed.String()
}
