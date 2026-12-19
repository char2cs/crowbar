//go:build darwin && cgo

package fsevents

import "time"

type inode struct {
	ino  uint64
	born time.Time
}
