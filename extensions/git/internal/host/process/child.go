package process

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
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
		return spawn.Chunk{}, false, fmt.Errorf("process: read: %w", host.Error(c.imports.Release, *witErr))
	}
	piece := result.OK().Some()
	if piece == nil {
		return spawn.Chunk{}, false, nil
	}
	return decodeChunk(c.imports.Release, piece), true, nil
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
		return 0, fmt.Errorf("process: wait: %w", host.Error(c.imports.Release, *witErr))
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

func decodeChunk(
	release handover.Release,
	piece *witprocess.Chunk,
) spawn.Chunk {
	if data := piece.Stderr(); data != nil {
		return spawn.Chunk{Stderr: true, Data: handover.Values(release, *data)}
	}
	return spawn.Chunk{Data: handover.Values(release, *piece.Stdout())}
}
