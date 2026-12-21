package filesystemhost

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	offsetReason = "offset is out of range"
	unknownDepth = tree.Depth(-1)
)

type Fsimport struct {
	gate   *processgate.ProcessGate
	roots  *processgate.ProcessRoots
	broker broker.Broker
}

func NewFsimport(
	gate *processgate.ProcessGate,
	roots *processgate.ProcessRoots,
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
		return witresult.BrokerFailed[[]uint8](err), nil
	}
	if offset > math.MaxInt64 {
		return witresult.BrokerFailed[[]uint8](fault.Invalid{Reason: offsetReason}), nil
	}
	data, err := f.broker.Reader.Read(scope, path, int64(offset), int64(length))
	if err != nil {
		return witresult.BrokerFailed[[]uint8](err), nil
	}
	return witresult.Succeeded(data), nil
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
		return witresult.BrokerFailed[witabi.Unit](err), nil
	}
	return witresult.Unit(f.broker.Writer.Write(scope, path, data)), nil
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
		return witresult.BrokerFailed[[]witfs.Entry](err), nil
	}
	entries, err := f.broker.Reader.List(scope, path)
	if err != nil {
		return witresult.BrokerFailed[[]witfs.Entry](err), nil
	}
	wired := make([]witfs.Entry, 0, len(entries))
	for _, entry := range entries {
		wired = append(wired, wireEntry(entry))
	}
	return witresult.Succeeded(wired), nil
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
		return witresult.BrokerFailed[witfs.Entry](err), nil
	}
	entry, err := f.broker.Reader.Stat(scope, path)
	if err != nil {
		return witresult.BrokerFailed[witfs.Entry](err), nil
	}
	return witresult.Succeeded(wireEntry(entry)), nil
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
		return witresult.BrokerFailed[witabi.Unit](err), nil
	}
	return witresult.Unit(f.broker.Remover.Remove(scope, path, brokerDepth(depth))), nil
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
		return witresult.BrokerFailed[witabi.Unit](err), nil
	}
	return witresult.Unit(f.broker.Writer.Rename(scope, from, to)), nil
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
		return witresult.BrokerFailed[witabi.Unit](err), nil
	}
	return witresult.Unit(f.broker.Writer.Mkdir(scope, path)), nil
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
