//go:build !darwin

package watch

import "github.com/fsnotify/fsnotify"

type op = fsnotify.Op

const (
	opCreate = fsnotify.Create
	opWrite  = fsnotify.Write
	opRemove = fsnotify.Remove
	opRename = fsnotify.Rename
	opChmod  = fsnotify.Chmod
)
