package output

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

type Streams struct {
	Stdout io.Writer
	Stderr io.Writer
}

func (s Streams) Drain(child spawn.Child) error {
	for {
		chunk, found, err := child.Read()
		if err != nil || !found {
			return err
		}
		if _, err = s.sink(chunk).Write(chunk.Data); err != nil {
			return err
		}
	}
}

func (s Streams) sink(chunk spawn.Chunk) io.Writer {
	if chunk.Stderr {
		return s.Stderr
	}
	return s.Stdout
}
