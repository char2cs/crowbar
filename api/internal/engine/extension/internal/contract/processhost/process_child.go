package processhost

import (
	"context"
	"errors"
	"io"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const exitReason = "exit code is out of range"

type processChild struct {
	proc broker.Process
}

func (c processChild) Read(
	ctx context.Context,
) (
	result witabi.Result[*witprocess.Chunk, wittypes.Error],
	err error,
) {
	chunk, err := c.proc.Read(ctx)
	if errors.Is(err, io.EOF) {
		return witresult.Succeeded[*witprocess.Chunk](nil), nil
	}
	if err != nil {
		return witresult.BrokerFailed[*witprocess.Chunk](err), nil
	}
	wired := wireChunk(chunk)
	return witresult.Succeeded(&wired), nil
}

func (c processChild) Wait(
	ctx context.Context,
) (
	result witabi.Result[int32, wittypes.Error],
	err error,
) {
	code, err := c.proc.Wait(ctx)
	if err != nil {
		return witresult.BrokerFailed[int32](err), nil
	}
	if code < math.MinInt32 || code > math.MaxInt32 {
		return witresult.BrokerFailed[int32](fault.Failed{Reason: exitReason}), nil
	}
	return witresult.Succeeded(int32(code)), nil
}

func (c processChild) Kill(
	_ context.Context,
) (
	err error,
) {
	c.proc.Drop()
	return nil
}

func (c processChild) Drop(
	_ context.Context,
) (
	err error,
) {
	c.proc.Drop()
	return nil
}

func wireChunk(
	chunk stream.Chunk,
) (
	wired witprocess.Chunk,
) {
	if chunk.Stream == stream.Stderr {
		return witprocess.ChunkStderr{Value: chunk.Data}
	}
	return witprocess.ChunkStdout{Value: chunk.Data}
}
