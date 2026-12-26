//go:build roundtrip

package work

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtprocess "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/process"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type child struct {
	owner *Process
	reads int
}

func (c *child) Read(
	_ context.Context,
) (
	rtabi.Result[*rtprocess.Chunk, rttypes.Error],
	error,
) {
	c.reads++
	chunks := []*rtprocess.Chunk{
		verify.Ptr[rtprocess.Chunk](rtprocess.ChunkStdout{Value: []uint8{1}}),
		verify.Ptr[rtprocess.Chunk](rtprocess.ChunkStderr{Value: []uint8{2, 3}}),
		nil,
	}
	return verify.Ok(chunks[(c.reads-1)%len(chunks)])
}

func (c *child) Wait(
	_ context.Context,
) (
	rtabi.Result[int32, rttypes.Error],
	error,
) {
	return verify.Ok(int32(-3))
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
