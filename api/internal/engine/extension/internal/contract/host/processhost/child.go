package processhost

import (
	"context"
	"errors"
	"io"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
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
		return outcome.Succeeded[*runtime.ProcessChunk](nil), nil
	}
	if err != nil {
		return outcome.BrokerFailed[*runtime.ProcessChunk](err), nil
	}
	wired := wireChunk(chunk)
	return outcome.Succeeded(&wired), nil
}

func (c processChild) Wait(
	ctx context.Context,
) (
	result runtime.Result[int32, runtime.Error],
	err error,
) {
	code, err := c.proc.Wait(ctx)
	if err != nil {
		return outcome.BrokerFailed[int32](err), nil
	}
	if code < math.MinInt32 || code > math.MaxInt32 {
		return outcome.BrokerFailed[int32](fault.Failed{Reason: exitReason}), nil
	}
	return outcome.Succeeded(int32(code)), nil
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
	chunk broker.OutputChunk,
) (
	wired runtime.ProcessChunk,
) {
	if chunk.Stream == broker.Stderr {
		return runtime.ProcessChunkStderr{Value: chunk.Data}
	}
	return runtime.ProcessChunkStdout{Value: chunk.Data}
}
