package untracked

import "io"

type Target interface {
	io.Writer
	Started() bool
}
