package wire

import "io"

type Connection interface {
	Caller
	io.Closer
}
