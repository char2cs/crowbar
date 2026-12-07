package model

type OutputChunk struct {
	Stream    OutputStream
	Data      []byte
	Truncated bool
}
