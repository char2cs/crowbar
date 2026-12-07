//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type child struct {
	owner *Process
	reads int
}

func (c *child) Read(
	_ context.Context,
) (
	bindings.Result[*bindings.ProcessChunk, bindings.Error],
	error,
) {
	c.reads++
	chunks := []*bindings.ProcessChunk{
		ptr[bindings.ProcessChunk](bindings.ProcessChunkStdout{Value: []uint8{1}}),
		ptr[bindings.ProcessChunk](bindings.ProcessChunkStderr{Value: []uint8{2, 3}}),
		nil,
	}
	return ok(chunks[(c.reads-1)%len(chunks)])
}

func (c *child) Wait(
	_ context.Context,
) (
	bindings.Result[int32, bindings.Error],
	error,
) {
	return ok(int32(-3))
}

func (c *child) Kill(_ context.Context) error {
	c.owner.mu.Lock()
	c.owner.kills++
	c.owner.mu.Unlock()
	return nil
}

func (c *child) Drop(_ context.Context) error {
	c.owner.mu.Lock()
	c.owner.drops++
	c.owner.mu.Unlock()
	return nil
}
