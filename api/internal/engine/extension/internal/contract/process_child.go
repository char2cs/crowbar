package contract

import (
	"context"
	"errors"
	"io"
	"math"

	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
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
		return succeeded[*witprocess.Chunk](nil), nil
	}
	if err != nil {
		return brokerFailed[*witprocess.Chunk](err), nil
	}
	wired := wireChunk(chunk)
	return succeeded(&wired), nil
}

func (c processChild) Wait(
	ctx context.Context,
) (
	result witabi.Result[int32, wittypes.Error],
	err error,
) {
	code, err := c.proc.Wait(ctx)
	if err != nil {
		return brokerFailed[int32](err), nil
	}
	if code < math.MinInt32 || code > math.MaxInt32 {
		return brokerFailed[int32](fault.Failed{Reason: exitReason}), nil
	}
	return succeeded(int32(code)), nil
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
