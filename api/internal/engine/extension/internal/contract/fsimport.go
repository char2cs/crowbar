package contract

import (
	"context"
	"math"

	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	offsetReason = "offset is out of range"
	unknownDepth = tree.Depth(-1)
)

type Fsimport struct {
	gate   *ProcessGate
	roots  *ProcessRoots
	broker broker.Broker
}

func NewFsimport(
	gate *ProcessGate,
	roots *ProcessRoots,
	host broker.Broker,
) *Fsimport {
	return &Fsimport{gate: gate, roots: roots, broker: host}
}

func (f *Fsimport) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result witabi.Result[[]uint8, wittypes.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return brokerFailed[[]uint8](err), nil
	}
	if offset > math.MaxInt64 {
		return brokerFailed[[]uint8](fault.Invalid{Reason: offsetReason}), nil
	}
	data, err := f.broker.Reader.Read(scope, path, int64(offset), int64(length))
	if err != nil {
		return brokerFailed[[]uint8](err), nil
	}
	return succeeded(data), nil
}

func (f *Fsimport) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[witabi.Unit](err), nil
	}
	return unit(f.broker.Writer.Write(scope, path, data)), nil
}

func (f *Fsimport) List(
	ctx context.Context,
	path string,
) (
	result witabi.Result[[]witfs.Entry, wittypes.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return brokerFailed[[]witfs.Entry](err), nil
	}
	entries, err := f.broker.Reader.List(scope, path)
	if err != nil {
		return brokerFailed[[]witfs.Entry](err), nil
	}
	wired := make([]witfs.Entry, 0, len(entries))
	for _, entry := range entries {
		wired = append(wired, wireEntry(entry))
	}
	return succeeded(wired), nil
}

func (f *Fsimport) Stat(
	ctx context.Context,
	path string,
) (
	result witabi.Result[witfs.Entry, wittypes.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return brokerFailed[witfs.Entry](err), nil
	}
	entry, err := f.broker.Reader.Stat(scope, path)
	if err != nil {
		return brokerFailed[witfs.Entry](err), nil
	}
	return succeeded(wireEntry(entry)), nil
}

func (f *Fsimport) Remove(
	ctx context.Context,
	path string,
	depth witfs.Depth,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[witabi.Unit](err), nil
	}
	return unit(f.broker.Remover.Remove(scope, path, brokerDepth(depth))), nil
}

func (f *Fsimport) Rename(
	ctx context.Context,
	from string,
	to string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[witabi.Unit](err), nil
	}
	return unit(f.broker.Writer.Rename(scope, from, to)), nil
}

func (f *Fsimport) Mkdir(
	ctx context.Context,
	path string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[witabi.Unit](err), nil
	}
	return unit(f.broker.Writer.Mkdir(scope, path)), nil
}

func (f *Fsimport) reading(
	ctx context.Context,
) (
	scope tree.Scope,
	err error,
) {
	return f.scope(ctx, registry.FSReadCapability, registry.FSReadWriteCapability)
}

func (f *Fsimport) writing(
	ctx context.Context,
) (
	scope tree.Scope,
	err error,
) {
	return f.scope(ctx, registry.FSReadWriteCapability)
}

func (f *Fsimport) scope(
	ctx context.Context,
	capabilities ...registry.Capability,
) (
	scope tree.Scope,
	err error,
) {
	call, err := f.gate.Require(ctx, capabilities...)
	if err != nil {
		return tree.Scope{}, err
	}
	return f.roots.Scope(ctx, call)
}

func brokerDepth(
	depth witfs.Depth,
) (
	wired tree.Depth,
) {
	if depth == witfs.DepthSingle {
		return tree.DepthSingle
	}
	if depth == witfs.DepthTree {
		return tree.DepthTree
	}
	return unknownDepth
}
