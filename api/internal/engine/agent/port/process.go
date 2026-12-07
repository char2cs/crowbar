package port

import "io"

type Process interface {
	Stdin() io.WriteCloser
	Stdout() io.ReadCloser
	Kill() error
}
