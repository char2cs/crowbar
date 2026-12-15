package process

import (
	"fmt"
	"github.com/char2cs/crowbar/extensions/git/internal/host/failure"
	"slices"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const releasedMessage = "child already released"

type child struct {
	imports  Imports
	handle   uint32
	released bool
}

func (c *child) Read() (
	chunk cli.Chunk,
	found bool,
	err error,
) {
	if c.released {
		return cli.Chunk{}, false, guest.Failed(releasedMessage)
	}
	result := c.imports.Read(c.handle)
	if witErr := result.Err(); witErr != nil {
		return cli.Chunk{}, false, fmt.Errorf("process: read: %w", failure.Decode(*witErr))
	}
	piece := result.OK().Some()
	if piece == nil {
		return cli.Chunk{}, false, nil
	}
	return decodeChunk(piece), true, nil
}

func (c *child) Wait() (
	exit int32,
	err error,
) {
	if c.released {
		return 0, guest.Failed(releasedMessage)
	}
	defer c.release()
	result := c.imports.Wait(c.handle)
	if witErr := result.Err(); witErr != nil {
		return 0, fmt.Errorf("process: wait: %w", failure.Decode(*witErr))
	}
	return *result.OK(), nil
}

func (c *child) Kill() {
	if c.released {
		return
	}
	c.imports.Kill(c.handle)
	c.release()
}

func (c *child) release() {
	c.imports.Drop(c.handle)
	c.released = true
}

func decodeChunk(piece *witprocess.Chunk) cli.Chunk {
	if data := piece.Stderr(); data != nil {
		return cli.Chunk{Stderr: true, Data: slices.Clone(data.Slice())}
	}
	return cli.Chunk{Data: slices.Clone(piece.Stdout().Slice())}
}
