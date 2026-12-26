//go:build darwin && cgo

package fsevent

import "time"

type inode struct {
	ino  uint64
	born time.Time
	dir  bool
}

func (i inode) isOldDirectory(
	flags uint32,
) bool {
	return i.dir && flags&flagCreated != 0 && flags&flagRescan == 0
}
