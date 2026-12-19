package contract

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	offsetReason = "offset is out of range"
	unknownDepth = tree.Depth(-1)
)

type Fsimport struct {
	gate   *ProcessGate
	roots  *ProcessRoots
	broker *broker.Broker
}

func NewFsimport(
	gate *ProcessGate,
	roots *ProcessRoots,
	host *broker.Broker,
) *Fsimport {
	return &Fsimport{gate: gate, roots: roots, broker: host}
}

func (f *Fsimport) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result runtime.Result[[]uint8, runtime.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return brokerFailed[[]uint8](err), nil
	}
	if offset > math.MaxInt64 {
		return brokerFailed[[]uint8](model.Invalid{Reason: offsetReason}), nil
	}
	data, err := f.broker.Read(scope, path, int64(offset), int64(length))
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
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[runtime.Unit](err), nil
	}
	return unit(f.broker.Write(scope, path, data)), nil
}

func (f *Fsimport) List(
	ctx context.Context,
	path string,
) (
	result runtime.Result[[]runtime.FsEntry, runtime.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return brokerFailed[[]runtime.FsEntry](err), nil
	}
	entries, err := f.broker.List(scope, path)
	if err != nil {
		return brokerFailed[[]runtime.FsEntry](err), nil
	}
	wired := make([]runtime.FsEntry, 0, len(entries))
	for _, entry := range entries {
		wired = append(wired, wireEntry(entry))
	}
	return succeeded(wired), nil
}

func (f *Fsimport) Stat(
	ctx context.Context,
	path string,
) (
	result runtime.Result[runtime.FsEntry, runtime.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return brokerFailed[runtime.FsEntry](err), nil
	}
	entry, err := f.broker.Stat(scope, path)
	if err != nil {
		return brokerFailed[runtime.FsEntry](err), nil
	}
	return succeeded(wireEntry(entry)), nil
}

func (f *Fsimport) Remove(
	ctx context.Context,
	path string,
	depth runtime.FsDepth,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[runtime.Unit](err), nil
	}
	return unit(f.broker.Remove(scope, path, brokerDepth(depth))), nil
}

func (f *Fsimport) Rename(
	ctx context.Context,
	from string,
	to string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[runtime.Unit](err), nil
	}
	return unit(f.broker.Rename(scope, from, to)), nil
}

func (f *Fsimport) Mkdir(
	ctx context.Context,
	path string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return brokerFailed[runtime.Unit](err), nil
	}
	return unit(f.broker.Mkdir(scope, path)), nil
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
	depth runtime.FsDepth,
) (
	wired tree.Depth,
) {
	if depth == runtime.FsDepthSingle {
		return tree.DepthSingle
	}
	if depth == runtime.FsDepthTree {
		return tree.DepthTree
	}
	return unknownDepth
}
