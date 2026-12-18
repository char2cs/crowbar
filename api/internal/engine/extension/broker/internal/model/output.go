package model

type OutputChunk struct {
	Stream    OutputStream
	Data      []byte
	Truncated bool
}

type OutputStream int

const (
	Stdout OutputStream = iota
	Stderr
)
