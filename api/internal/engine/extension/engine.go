package extension

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/startup"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/wiring"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	portthread "github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

type engine struct {
	registry      registry.Registry
	reader        registry.Reader
	unpacker      bundle.Unpacker
	home          string
	startup       startup.Startup
	bundles       serve.Files
	local         local.Local
	wasm          instance.Runtime
	cache         interface{ CacheEntries() (count int, err error) }
	broker        broker.Broker
	contract      contract.Contract
	containment   containment.Containment
	crashing      sync.Mutex
	inflight      inflight.Inflight
	safemode      safemode.Booter
	bootBlame     atomic.Pointer[health.SafeMode]
	continuations continuation.Table
	admissions    interop.Admitter
	timers        schedule.Timers
	errands       courier.Courier
	decorations   decoration.Store
	constraints   constraint.Store
	hosts         host.Table
	handoff       migrationhost.HandoffStore
	migrations    migratorport.ExportMigrateStorage
	upgrade       migration.Upgrade
	operations    supplier.Ledger
	gate          gate.Gate
	replays       idempotency.Store
	statusLines   logstatus.Book
	opened        space.Set
	imports       contract.ImportPorts
	clock         clock.Clock
	reporter      report.Sink
	signals       signal.Sender
	logger        *slog.Logger
	spaces        portspace.Reader
	folders       portfolder.Lister
	threads       portthread.Reader
	retire        func(ctx context.Context, held *registry.Record, next registry.Offer) error
	reach         space.Pruner
	ignores       space.Clearer
	stop          context.CancelFunc
	stopped       chan struct{}
	closed        atomic.Bool
}

const crashTeardownFailure = "extension: teardown of crashed extension failed"

func (e *engine) crashObserver(
	ctx context.Context,
) (
	changed func(id domainextension.ID, state crash.State),
) {
	return func(
		id domainextension.ID,
		state crash.State,
	) {
		if state == crash.StateCrashed {
			e.tearDownCrashed(ctx, id)
		}
		e.announce(id)
	}
}

func (e *engine) announce(
	id domainextension.ID,
) {
	e.signals.Signal(event.Signal{Name: event.ExtensionChanged, Target: id.String()})
}

func (e *engine) tearDownCrashed(
	ctx context.Context,
	id domainextension.ID,
) {
	e.crashing.Lock()
	defer e.crashing.Unlock()
	if !e.crashed(id) {
		return
	}
	if err := e.teardown(ctx, id, e.displayName(id), e.stopProcesses, keepShown); err != nil {
		e.logger.ErrorContext(ctx, crashTeardownFailure, "extension", id, "error", err)
	}
}

func (e *engine) crashed(
	id domainextension.ID,
) bool {
	return e.containment.Status.Status(id).State == crash.StateCrashed
}

func (e *engine) stopProcesses(
	ctx context.Context,
	id domainextension.ID,
) error {
	e.broker.Runner.Drain(ctx, launch.StopScope{Owner: id})
	return nil
}

func BundledGit() []byte {
	return seed.EmbeddedGit()
}

func New(
	ctx context.Context,
	ports wire.Ports,
) (
	built Extension,
) {
	timer := clock.NewWall()
	ledger := supplier.NewLedger(ports.Operations.Starter, ports.Operations.Finisher, ports.Operations.Lease)
	handoff := migrationhost.NewStore(ports.Stores.Migration)
	unpacker := bundle.NewUnpacker(ports.Home, declaration.Decoder(registry.Decode), ports.Wasm)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	replays := idempotency.New(ports.Stores.Idempotency, timer)
	impl := &engine{
		registry:      ports.Registry,
		reader:        registry.NewReader(unpacker.Reader),
		unpacker:      unpacker,
		home:          ports.Home,
		bundles:       serve.New(ports.Home, declaration.Decoder(registry.Decode)),
		local:         local.New(ports.Home, ""),
		wasm:          ports.Wasm,
		cache:         ports.Wasm,
		broker:        ports.Broker,
		contract:      contract.New(timer, replays, ledger, ports.Identifiers),
		inflight:      inflight.New(ports.State),
		continuations: continuation.New(timer),
		decorations:   decoration.New(persist.NewGormAtomic(ports.Stores.Revisions), ports.Signals),
		constraints:   constraint.New(ports.Stores.Constraints),
		hosts:         host.NewTable(),
		handoff:       handoff,
		migrations:    migrationhost.NewTransaction(ports.Storage, ports.Registry.Accepting),
		operations:    ledger,
		statusLines:   logstatus.New(ports.Signals),
		replays:       replays,
		opened:        space.NewSet(),
		clock:         timer,
		reporter:      report.NewSlog(ports.Logger),
		signals:       ports.Signals,
		logger:        ports.Logger,
		spaces:        ports.Spaces,
		folders:       ports.Folders.Lister,
		threads:       ports.Threads.Reader,
		ignores:       space.NewClearer(ports.Spaces, ports.Folders.Lister, ports.Folders.Ignore),
		stop:          stop,
		stopped:       make(chan struct{}),
	}
	impl.admissions = interop.NewAdmitter(ports.Registry.Routing, ports.Registry.Approvals.Grants(), supplier.Router(impl.serve), impl.countDenial)
	impl.containment = containment.New(timer.Now, impl.crashObserver(context.WithoutCancel(ctx)))
	impl.gate = gate.New(impl.On, impl.refusedWrite)
	impl.errands = courier.New(carrier{engine: impl})
	cover := wiring.Cover(ports)
	impl.imports = wiring.Imports(ports, wiring.Parts{
		Gate:        impl.gate,
		Operations:  impl.operations,
		Constraints: impl.constraints,
		Decorations: impl.decorations,
		Status:      impl.statusLines,
		Handoff:     impl.handoff,
		Opener:      impl.continuations.Waiter,
		Settler:     impl.continuations.Settler,
		Leases:      impl.hosts,
		Providers:   supplier.Router(impl.serve),
		Errands:     impl.errands.Sender,
		Denied:      impl.countDenial,
	}, cover)
	impl.reach = space.NewPruner(ports.Spaces, ports.Folders.Lister, ports.Folders.Ignore, cover, impl.constraints, impl.decorations)
	impl.upgrade = migration.NewUpgrade(ports.Registry, impl.enabled, impl.opener, impl.migratorFor, impl.inflight, timer, impl.reporter)
	impl.timers = schedule.New(timer, schedule.DispatchFunc(impl.dispatch))
	impl.safemode = safemode.NewBooter(ports.State, timer.Now, impl.disableAll, ports.Logger)
	impl.retire = startup.Retiring(ports.Logger, impl.currentOffer, ports.Retirer)
	impl.startup = startup.New(startup.Ports{
		Home:      ports.Home,
		Logger:    ports.Logger,
		Leftovers: unpacker.Removal,
		Records:   ports.Registry.Records,
		Failing:   ports.Registry.Accepting,
		Installer: bundle.NewBundledUnpacker(ports.Home, declaration.Decoder(registry.Decode), ports.Wasm),
		Enroller:  registry.NewEnroll(ports.Registry, impl.reader, timer.Now, impl.retire),
		Bundled:   ports.Bundled,
		Declare:   impl.declare,
		Live:      impl.goLive,
	})
	go impl.runBackground(background, impl.timers, impl.errands)
	return Extension{
		Action: impl, Dispatch: impl, Tool: impl, Wait: impl, Hook: impl, Space: impl,
		Target: impl, View: impl, Contribution: impl, Registry: impl, Grant: impl, Display: impl,
		Package: impl, Decision: impl, Process: impl, Power: impl,
	}
}

func (e *engine) runBackground(
	ctx context.Context,
	timers schedule.Timers,
	errands courier.Courier,
) {
	defer close(e.stopped)
	var running sync.WaitGroup
	running.Go(func() { timers.Runner.Run(ctx) })
	running.Go(func() { errands.Runner.Run(ctx) })
	running.Wait()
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

const installedFailure = "extension: safe mode: list installed: %w"

func (e *engine) serve(
	ctx context.Context,
	provider domainextension.ID,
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
	exports, err := e.exports(ctx, provider, host.ServeRoute(pool.Demand{Lane: poolLane(lane), Kind: iface + targetSeparator + function}), e.standard)
	if err != nil {
		return "", err
	}
	return exports.Serve(bound.BindChain(ctx, chain), iface, function, args, built)
}

func (e *engine) disableAll(
	ctx context.Context,
) error {
	ids, err := e.unpacker.Catalog.Installed()
	if err != nil {
		return fmt.Errorf(installedFailure, err)
	}
	var failures []error
	for _, id := range ids {
		failures = append(failures, e.Disable(ctx, id))
	}
	return errors.Join(failures...)
}

func (e *engine) dispatch(
	_ context.Context,
	tick schedule.Tick,
) {
	e.errands.Sender.Send(courier.Errand{
		Extension: tick.Extension,
		Event:     tick.Event,
		SpaceID:   tick.Subject.SpaceID,
		ThreadID:  tick.Subject.ThreadID,
	})
}

const (
	offReason    = "%s is off"
	startFailure = "extension: start %s: %w"
)

func (e *engine) host(
	ctx context.Context,
	id domainextension.ID,
) (
	running *host.Host,
	err error,
) {
	if e.closed.Load() || !e.enabled(id) {
		return nil, e.offError(id)
	}
	return e.hosts.Ensure(id, func() (
		*host.Host,
		error,
	) {
		return e.start(ctx, id)
	})
}

func (e *engine) countDenial(
	id domainextension.ID,
) {
	e.containment.Runner.Denied(id)
}

func (e *engine) refusedWrite(
	id domainextension.ID,
) error {
	return verdict.Off{Reason: fmt.Sprintf(offReason, e.displayName(id))}
}

func (e *engine) offError(
	id domainextension.ID,
) error {
	return fault.Unavailable{Reason: fmt.Sprintf(offReason, e.displayName(id))}
}

func (e *engine) component(
	id domainextension.ID,
) (
	wasm []byte,
	limits guest.Limits,
	err error,
) {
	manifest, err := e.unpacker.Reader.Manifest(id)
	if err != nil {
		return nil, guest.Limits{}, err
	}
	spec, err := registry.Decode(manifest)
	if err != nil {
		return nil, guest.Limits{}, err
	}
	wasm, err = e.unpacker.Reader.File(id, spec.Wasm)
	if err != nil {
		return nil, guest.Limits{}, err
	}
	return wasm, guest.Limits{Memory: spec.Memory, CPU: spec.CPU}, nil
}

func (e *engine) opener(
	ctx context.Context,
	id domainextension.ID,
) (
	opener instance.Opener,
	err error,
) {
	component, limits, err := e.component(id)
	if err != nil {
		return nil, fmt.Errorf(startFailure, id, err)
	}
	module, err := e.wasm.Compile(ctx, component)
	if err != nil {
		return nil, fmt.Errorf(startFailure, id, err)
	}
	return instance.NewRuntimeOpener(e.wasm, module, e.contract.Imports(id, e.imports), limits), nil
}

func (e *engine) start(
	ctx context.Context,
	id domainextension.ID,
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

func (e *engine) standard(
	ctx context.Context,
	id domainextension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return e.marked(ctx, id, e.containment.Runner.Run, invoke)
}

func (e *engine) pulled(
	ctx context.Context,
	id domainextension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return e.marked(ctx, id, e.containment.Runner.RunPulled, invoke)
}

func (e *engine) job(
	name string,
) host.Runner {
	run := e.containment.Runner.Job(name)
	return func(
		ctx context.Context,
		id domainextension.ID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		results []any,
		err error,
	) {
		return e.marked(ctx, id, run, invoke)
	}
}

func (e *engine) marked(
	ctx context.Context,
	id domainextension.ID,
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
	return results, errors.Join(err, e.leave(id))
}

func (e *engine) leave(
	id domainextension.ID,
) error {
	if err := e.inflight.Leave(id); err != nil {
		return fmt.Errorf(inflightFailure, id, err)
	}
	return nil
}

func (e *engine) Local() local.Local {
	return e.local
}

func (e *engine) On(
	id domainextension.ID,
) bool {
	return e.registry.Reading.On(id) && !e.crashed(id)
}

func (e *engine) Display(
	id domainextension.ID,
) (
	name string,
	enabled bool,
) {
	return e.registry.Reading.Display(id)
}

func candidateOf(
	unpacked unpack.Result,
) (
	offered registry.Candidate,
) {
	offered.ID = unpacked.ID
	offered.Release.Version = typed(offered.Release.Version, unpacked.Version)
	offered.Release.Digest = unpacked.Digest
	return offered
}

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
}

func (e *engine) NeverHeldSecrets(
	ctx context.Context,
	id domainextension.ID,
) (
	never bool,
	err error,
) {
	never, err = e.registry.Approvals.NeverAskedSecrets(ctx, id)
	if err != nil {
		return false, fmt.Errorf(removeFailure, id, err)
	}
	return never, nil
}
