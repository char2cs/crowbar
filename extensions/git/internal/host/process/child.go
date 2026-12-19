package process

import (
	"fmt"
	"slices"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

const releasedMessage = "child already released"

type child struct {
	imports  Imports
	handle   uint32
	released bool
}

func (c *child) Read() (
	chunk spawn.Chunk,
	found bool,
	err error,
) {
	if c.released {
		return spawn.Chunk{}, false, problem.Failed(releasedMessage)
	}
	result := c.imports.Read(c.handle)
	if witErr := result.Err(); witErr != nil {
		return spawn.Chunk{}, false, fmt.Errorf("process: read: %w", wit.Error(*witErr))
	}
	piece := result.OK().Some()
	if piece == nil {
		return spawn.Chunk{}, false, nil
	}
	return decodeChunk(piece), true, nil
}

func (c *child) Wait() (
	exit int32,
	err error,
) {
	if c.released {
		return 0, problem.Failed(releasedMessage)
	}
	defer c.release()
	result := c.imports.Wait(c.handle)
	if witErr := result.Err(); witErr != nil {
		return 0, fmt.Errorf("process: wait: %w", wit.Error(*witErr))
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

func decodeChunk(piece *witprocess.Chunk) spawn.Chunk {
	if data := piece.Stderr(); data != nil {
		return spawn.Chunk{Stderr: true, Data: slices.Clone(data.Slice())}
	}
	return spawn.Chunk{Data: slices.Clone(piece.Stdout().Slice())}
}
