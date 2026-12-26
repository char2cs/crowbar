//go:build !darwin

package stream

import "github.com/fsnotify/fsnotify"

type Op = fsnotify.Op

const (
	OpCreate = fsnotify.Create
	OpWrite  = fsnotify.Write
	OpRemove = fsnotify.Remove
	OpRename = fsnotify.Rename
	OpChmod  = fsnotify.Chmod
)
