package process

type OutputChunk struct {
	Stream    OutputStream
	Data      []byte
	Truncated bool
}
