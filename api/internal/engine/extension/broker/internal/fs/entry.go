package fs

import "time"

type Entry struct {
	Name    string
	Kind    Kind
	Size    int64
	ModTime time.Time
}
