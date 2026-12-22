//go:build darwin && cgo

package fsevent

import "time"

type inode struct {
	ino  uint64
	born time.Time
}
