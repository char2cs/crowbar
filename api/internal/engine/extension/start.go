package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	offReason    = "%s is off"
	startFailure = "extension: start %s: %w"
)

func (e *Extension) host(
	ctx context.Context,
	id domain.ExtensionID,
) (
	running *host.Host,
	err error,
) {
	if e.closed.Load() || !e.enabled(id) {
		return nil, model.Unavailable{Reason: fmt.Sprintf(offReason, e.displayName(id))}
	}
	return e.hosts.Ensure(id, func() (
		*host.Host,
		error,
	) {
		return e.start(ctx, id)
	})
}

func (e *Extension) component(
	id domain.ExtensionID,
) (
	wasm []byte,
	err error,
) {
	manifest, err := e.unpacker.Manifest(id)
	if err != nil {
		return nil, err
	}
	spec, err := registry.Decode(manifest)
	if err != nil {
		return nil, err
	}
	return e.unpacker.File(id, spec.Wasm)
}

func (e *Extension) opener(
	ctx context.Context,
	id domain.ExtensionID,
) (
	opener *pool.RuntimeOpener,
	err error,
) {
	component, err := e.component(id)
	if err != nil {
		return nil, fmt.Errorf(startFailure, id, err)
	}
	module, err := e.wasm.Compile(ctx, component)
	if err != nil {
		return nil, fmt.Errorf(startFailure, id, err)
	}
	return pool.NewRuntimeOpener(e.wasm, module, e.contract.Imports(id, e.imports)), nil
}

func (e *Extension) start(
	ctx context.Context,
	id domain.ExtensionID,
) (
	started *host.Host,
	err error,
) {
	opener, err := e.opener(ctx, id)
	if err != nil {
		return nil, err
	}
	return &host.Host{Pool: pool.New(opener, e.clock, e.reporter)}, nil
}
