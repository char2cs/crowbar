package running

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

const (
	startFailure = "extension: start %s: %w"
	serveKind    = "/"
)

type starter struct {
	ports Ports
	guard host.Runner
}

func (s *starter) Exports(
	ctx context.Context,
	id extension.ID,
	delivery host.Route,
	run host.Runner,
) (
	exports exporter.Exports,
	err error,
) {
	started, err := s.host(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.ports.Contract.Exports(host.NewInstance(id, started.Pool, delivery, run), id, s.ports.Name(id)), nil
}

func (s *starter) Opener(
	ctx context.Context,
	id extension.ID,
) (
	opener instance.Opener,
	err error,
) {
	component, limits, err := s.component(id)
	if err != nil {
		return nil, fmt.Errorf(startFailure, id, err)
	}
	module, err := s.ports.Wasm.Compile(ctx, component)
	if err != nil {
		return nil, fmt.Errorf(startFailure, id, err)
	}
	return instance.NewRuntimeOpener(s.ports.Wasm, module, s.ports.Contract.Imports(id, *s.ports.Imports), limits), nil
}

func (s *starter) Serve(
	ctx context.Context,
	provider extension.ID,
	lane interopport.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain bound.ContextChain,
) (
	result string,
	err error,
) {
	exports, err := s.Exports(ctx, provider, host.ServeRoute(pool.Demand{Lane: poolLane(lane), Kind: iface + serveKind + function}), s.guard)
	if err != nil {
		return "", err
	}
	return exports.Serve(bound.BindChain(ctx, chain), iface, function, args, built)
}

func poolLane(
	lane interopport.InteropLane,
) (
	mapped pool.Lane,
) {
	if lane == interopport.InteropBackgroundLane {
		return pool.Background
	}
	return pool.User
}

func (s *starter) host(
	ctx context.Context,
	id extension.ID,
) (
	running *host.Host,
	err error,
) {
	if err := s.ports.Admit(id); err != nil {
		return nil, err
	}
	return s.ports.Hosts.Ensure(id, func() (
		*host.Host,
		error,
	) {
		return s.start(ctx, id)
	})
}

func (s *starter) start(
	ctx context.Context,
	id extension.ID,
) (
	started *host.Host,
	err error,
) {
	opener, err := s.Opener(ctx, id)
	if err != nil {
		return nil, err
	}
	return &host.Host{Pool: pool.New(opener, s.ports.Clock, s.ports.Reporter)}, nil
}

func (s *starter) component(
	id extension.ID,
) (
	wasm []byte,
	limits guest.Limits,
	err error,
) {
	manifest, err := s.ports.Reader.Manifest(id)
	if err != nil {
		return nil, guest.Limits{}, err
	}
	spec, err := registry.Decode(manifest)
	if err != nil {
		return nil, guest.Limits{}, err
	}
	wasm, err = s.ports.Reader.File(id, spec.Wasm)
	if err != nil {
		return nil, guest.Limits{}, err
	}
	return wasm, guest.Limits{Memory: spec.Memory, CPU: spec.CPU}, nil
}
