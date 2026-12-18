package extension

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Extension struct {
	registry      *registry.Registry
	reader        *registry.Reader
	unpacker      *bundle.Unpacker
	home          string
	bundled       []byte
	bundles       *bundle.Server
	incoming      *incoming.Incoming
	wasm          Wasm
	broker        *broker.Broker
	contract      *contract.Contract
	containment   *containment.Containment
	inflight      *inflight.Inflight
	safemode      *safemode.Boot
	bootBlame     atomic.Pointer[SafeMode]
	continuations *continuation.Table
	timers        *schedule.Timers
	decorations   *decoration.Store
	constraints   *constraint.Store
	hosts         *host.Table
	handoff       *contract.MigrationStore
	migrations    *contract.MigrationTransaction
	operations    *operation.Ledger
	opened        *space.Set
	imports       contract.ImportPorts
	clock         clock.Wall
	reporter      *pool.SlogReporter
	logger        *slog.Logger
	spaces        port.SpaceReader
	ignores       space.Clearer
	stop          context.CancelFunc
	stopped       chan struct{}
	closed        atomic.Bool
}

func BundledGit() []byte {
	return bundle.EmbeddedGit()
}

func New(
	ctx context.Context,
	ports Ports,
) (
	extension *Extension,
) {
	clock := clock.NewWall()
	handoff := contract.NewMigrationStore(ports.Stores.Migration)
	unpacker := bundle.NewUnpacker(ports.Home, declaration.Decoder(registry.Decode), ports.Wasm)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	extension = &Extension{
		registry:      ports.Registry,
		reader:        registry.NewReader(unpacker),
		unpacker:      unpacker,
		home:          ports.Home,
		bundled:       ports.Bundled,
		bundles:       bundle.NewServer(ports.Home, declaration.Decoder(registry.Decode)),
		incoming:      incoming.New(ports.Home, ports.Logger),
		wasm:          ports.Wasm,
		broker:        ports.Broker,
		contract:      contract.New(clock, idempotency.New(ports.Stores.Idempotency, clock)),
		containment:   containment.New(clock.Now),
		inflight:      inflight.New(ports.State),
		continuations: continuation.New(clock),
		decorations:   decoration.New(decoration.NewGormAtomic(ports.Stores.Revisions), ports.Signals),
		constraints:   constraint.New(ports.Stores.Constraints),
		hosts:         host.NewTable(),
		handoff:       handoff,
		migrations:    contract.NewMigrationTransaction(handoff),
		operations:    operation.NewLedger(ports.Operations.Starter, ports.Operations.Finisher),
		opened:        space.NewSet(),
		clock:         clock,
		reporter:      pool.NewSlogReporter(ports.Logger),
		logger:        ports.Logger,
		spaces:        ports.Spaces,
		ignores:       space.Clearer{Spaces: ports.Spaces, Lister: ports.Folders.Lister, Ignore: ports.Folders.Ignore},
		stop:          stop,
		stopped:       make(chan struct{}),
	}
	extension.imports = extension.importPorts(ports)
	extension.timers = schedule.New(clock, scheduleDispatcher{extension: extension})
	extension.safemode = safemode.NewBoot(ports.State, clock.Now, safemodeDisabler{extension: extension})
	go extension.runTimers(background)
	return extension
}

func (e *Extension) runTimers(
	ctx context.Context,
) {
	defer close(e.stopped)
	e.timers.Run(ctx)
}

type eventAtomic struct {
	base port.StoreAtomic[RevisionRecord, string]
}

func (a eventAtomic) Atomically(
	ctx context.Context,
	fn func(native any) error,
) error {
	err := a.base.Atomically(ctx, func(tx port.StoreTx[RevisionRecord, string]) error {
		return fn(tx.Native())
	})
	if err != nil {
		return fmt.Errorf("extension: emit atomically: %w", err)
	}
	return nil
}

type providerRouter struct {
	extension *Extension
}

func (r providerRouter) Serve(
	ctx context.Context,
	provider domain.ExtensionID,
	lane contract.InteropLane,
	iface string,
	function string,
	args string,
	built model.Context,
	chain contract.ContextChain,
) (
	result string,
	err error,
) {
	exports, err := r.extension.exports(ctx, provider, host.ServeRoute(poolLane(lane)), r.extension.standard)
	if err != nil {
		return "", err
	}
	return exports.Serve(contract.BindChain(ctx, chain), iface, function, args, built)
}

func poolLane(
	lane contract.InteropLane,
) (
	mapped pool.Lane,
) {
	if lane == contract.InteropBackgroundLane {
		return pool.Background
	}
	return pool.User
}

const installedFailure = "extension: safe mode: list installed: %w"

type safemodeDisabler struct {
	extension *Extension
}

func (d safemodeDisabler) DisableAll(
	ctx context.Context,
) error {
	ids, err := d.extension.unpacker.Installed()
	if err != nil {
		return fmt.Errorf(installedFailure, err)
	}
	var failures []error
	for _, id := range ids {
		failures = append(failures, d.extension.Disable(ctx, id))
	}
	return errors.Join(failures...)
}

const (
	dispatchFailure = "extension: timer dispatch failed"
	targetSeparator = "/"
)

type scheduleDispatcher struct {
	extension *Extension
}

func (d scheduleDispatcher) Dispatch(
	ctx context.Context,
	tick schedule.Tick,
) {
	call, err := d.extension.scope(ctx, tick.SpaceID)
	if err == nil {
		target := tick.Extension.String() + targetSeparator + tick.Event + targetSeparator + tick.SpaceID
		err = d.extension.Signal(ctx, tick.Extension, tick.Event, target, signalPayload, call)
	}
	if err != nil {
		d.extension.logger.WarnContext(ctx, dispatchFailure, "extension", tick.Extension, "timer", tick.Event, "error", err)
	}
}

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

const inflightFailure = "extension: in-flight marker of %s: %w"

func (e *Extension) standard(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return e.marked(ctx, id, e.containment.Run, invoke)
}

func (e *Extension) pulled(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return e.marked(ctx, id, e.containment.RunPulled, invoke)
}

func (e *Extension) marked(
	ctx context.Context,
	id domain.ExtensionID,
	run host.Runner,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	if err = e.inflight.Enter(id); err != nil {
		return nil, fmt.Errorf(inflightFailure, id, err)
	}
	results, err = run(ctx, id, invoke)
	leaveErr := e.inflight.Leave(id)
	if leaveErr != nil {
		leaveErr = fmt.Errorf(inflightFailure, id, leaveErr)
	}
	return results, errors.Join(err, leaveErr)
}

func (e *Extension) On(
	id domain.ExtensionID,
) bool {
	return e.registry.On(id) && e.containment.Status(id).State != containment.CrashStateCrashed
}

func (e *Extension) Display(
	id domain.ExtensionID,
) (
	name string,
	enabled bool,
) {
	return e.registry.Display(id)
}
