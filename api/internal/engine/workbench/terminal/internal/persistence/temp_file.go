package persistence

import "io"

type tempFile interface {
	io.Writer
	Name() string
	Sync() error
	Close() error
}
