package extuiview

import "io"

type File struct {
	Digest string
	Size   int64
	Body   io.ReadCloser
}
