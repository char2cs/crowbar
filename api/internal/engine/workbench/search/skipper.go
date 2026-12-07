package search

import "io/fs"

type Skipper interface {
	Skip(absPath string, entry fs.DirEntry) bool
}
