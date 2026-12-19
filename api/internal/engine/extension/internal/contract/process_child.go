package contract

import (
	"context"
	"errors"
	"io"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const exitReason = "exit code is out of range"

type processChild struct {
	proc *broker.Process
}

func (c processChild) Read(
	ctx context.Context,
) (
	result runtime.Result[*runtime.ProcessChunk, runtime.Error],
	err error,
) {
	chunk, err := c.proc.Read(ctx)
	if errors.Is(err, io.EOF) {
		return succeeded[*runtime.ProcessChunk](nil), nil
	}
	if err != nil {
		return brokerFailed[*runtime.ProcessChunk](err), nil
	}
	wired := wireChunk(chunk)
	return succeeded(&wired), nil
}

func (c processChild) Wait(
	ctx context.Context,
) (
	result runtime.Result[int32, runtime.Error],
	err error,
) {
	code, err := c.proc.Wait(ctx)
	if err != nil {
		return brokerFailed[int32](err), nil
	}
	if code < math.MinInt32 || code > math.MaxInt32 {
		return brokerFailed[int32](model.Failed{Reason: exitReason}), nil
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
	wired runtime.ProcessChunk,
) {
	if chunk.Stream == stream.Stderr {
		return runtime.ProcessChunkStderr{Value: chunk.Data}
	}
	return runtime.ProcessChunkStdout{Value: chunk.Data}
}
