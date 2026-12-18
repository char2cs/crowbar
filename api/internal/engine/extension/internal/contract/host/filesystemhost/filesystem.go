package filesystemhost

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	offsetReason = "offset is out of range"
	unknownDepth = broker.Depth(-1)
)

type Filesystem interface {
	Read(
		ctx context.Context,
		path string,
		offset uint64,
		length uint32,
	) (
		result runtime.Result[[]uint8, runtime.Error],
		err error,
	)
	Write(
		ctx context.Context,
		path string,
		data []uint8,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	List(
		ctx context.Context,
		path string,
	) (
		result runtime.Result[[]runtime.FsEntry, runtime.Error],
		err error,
	)
	Stat(
		ctx context.Context,
		path string,
	) (
		result runtime.Result[runtime.FsEntry, runtime.Error],
		err error,
	)
	Remove(
		ctx context.Context,
		path string,
		depth runtime.FsDepth,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Rename(
		ctx context.Context,
		from string,
		to string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Mkdir(
		ctx context.Context,
		path string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type filesystem struct {
	gate   gate.Gate
	roots  boundary.Roots
	broker *broker.Broker
}

func New(
	gate gate.Gate,
	roots boundary.Roots,
	host *broker.Broker,
) Filesystem {
	return &filesystem{gate: gate, roots: roots, broker: host}
}

func (f *filesystem) Read(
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
		return outcome.BrokerFailed[[]uint8](err), nil
	}
	if offset > math.MaxInt64 {
		return outcome.BrokerFailed[[]uint8](fault.Invalid{Reason: offsetReason}), nil
	}
	data, err := f.broker.Read(scope, path, int64(offset), int64(length))
	if err != nil {
		return outcome.BrokerFailed[[]uint8](err), nil
	}
	return outcome.Succeeded(data), nil
}

func (f *filesystem) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return outcome.BrokerFailed[runtime.Unit](err), nil
	}
	return outcome.Unit(f.broker.Write(scope, path, data)), nil
}

func (f *filesystem) List(
	ctx context.Context,
	path string,
) (
	result runtime.Result[[]runtime.FsEntry, runtime.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return outcome.BrokerFailed[[]runtime.FsEntry](err), nil
	}
	entries, err := f.broker.List(scope, path)
	if err != nil {
		return outcome.BrokerFailed[[]runtime.FsEntry](err), nil
	}
	wired := make([]runtime.FsEntry, 0, len(entries))
	for _, entry := range entries {
		wired = append(wired, wireEntry(entry))
	}
	return outcome.Succeeded(wired), nil
}

func (f *filesystem) Stat(
	ctx context.Context,
	path string,
) (
	result runtime.Result[runtime.FsEntry, runtime.Error],
	err error,
) {
	scope, err := f.reading(ctx)
	if err != nil {
		return outcome.BrokerFailed[runtime.FsEntry](err), nil
	}
	entry, err := f.broker.Stat(scope, path)
	if err != nil {
		return outcome.BrokerFailed[runtime.FsEntry](err), nil
	}
	return outcome.Succeeded(wireEntry(entry)), nil
}

func (f *filesystem) Remove(
	ctx context.Context,
	path string,
	depth runtime.FsDepth,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return outcome.BrokerFailed[runtime.Unit](err), nil
	}
	return outcome.Unit(f.broker.Remove(scope, path, brokerDepth(depth))), nil
}

func (f *filesystem) Rename(
	ctx context.Context,
	from string,
	to string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return outcome.BrokerFailed[runtime.Unit](err), nil
	}
	return outcome.Unit(f.broker.Rename(scope, from, to)), nil
}

func (f *filesystem) Mkdir(
	ctx context.Context,
	path string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	scope, err := f.writing(ctx)
	if err != nil {
		return outcome.BrokerFailed[runtime.Unit](err), nil
	}
	return outcome.Unit(f.broker.Mkdir(scope, path)), nil
}

func (f *filesystem) reading(
	ctx context.Context,
) (
	scope broker.Scope,
	err error,
) {
	return f.scope(ctx, registry.FSReadCapability, registry.FSReadWriteCapability)
}

func (f *filesystem) writing(
	ctx context.Context,
) (
	scope broker.Scope,
	err error,
) {
	return f.scope(ctx, registry.FSReadWriteCapability)
}

func (f *filesystem) scope(
	ctx context.Context,
	capabilities ...registry.Capability,
) (
	scope broker.Scope,
	err error,
) {
	call, err := f.gate.Require(ctx, capabilities...)
	if err != nil {
		return broker.Scope{}, err
	}
	return f.roots.Scope(ctx, call)
}

func brokerDepth(
	depth runtime.FsDepth,
) (
	wired broker.Depth,
) {
	if depth == runtime.FsDepthSingle {
		return broker.DepthSingle
	}
	if depth == runtime.FsDepthTree {
		return broker.DepthTree
	}
	return unknownDepth
}
