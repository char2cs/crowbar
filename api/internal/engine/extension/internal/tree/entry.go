package tree

import "time"

const MaxReadLength = 4 << 20

type Entry struct {
	Name    string
	Kind    Kind
	Size    int64
	ModTime time.Time
}
