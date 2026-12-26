package process

import "io"

type Handle interface {
	Stdin() io.WriteCloser
	Stdout() io.ReadCloser
	Kill() error
}
