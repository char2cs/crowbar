//go:build darwin && cgo

package watch

import "time"

type inode struct {
	ino  uint64
	born time.Time
}
