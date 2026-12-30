package extension

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/announce"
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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inspect"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/running"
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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/toolcall"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/update"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/wiring"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	portthread "github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

type engine struct {
	inspect.Surface
	update.Intake
	offer.Reviewer
	standing      inspect.Standing
	instances     running.Instances
	serve         supplier.Router
	guard         running.Guard
	tools         toolcall.Caller
	offers        offer.Reader
	announcer     announce.Started
	keepers       []courier.Keeper
	bundles       serve.Files
	local         local.Local
	recovery      update.Recovery
	registry      registry.Registry
	reader        registry.Reader
	unpacker      bundle.Unpacker
	home          string
	startup       startup.Startup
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
	statusLines   logstatus.Book
	opened        space.Set
	imports       contract.ImportPorts
	signals       signal.Sender
	logger        *slog.Logger
	spaces        portspace.Reader
	folders       portfolder.Lister
	threads       portthread.Reader
	reach         space.Pruner
	ignores       space.Clearer
	stop          context.CancelFunc
	stopped       chan struct{}
	closed        atomic.Bool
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
	timer := ports.Clock
	ledger := supplier.NewLedger(ports.Operations.Starter, ports.Operations.Finisher, ports.Operations.Lease)
	unpacker := bundle.NewUnpacker(ports.Home, declaration.Decoder(registry.Decode), ports.Wasm)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	replays := idempotency.New(ports.Stores.Idempotency, timer)
	impl := &engine{
		registry:      ports.Registry,
		reader:        registry.NewReader(unpacker.Reader),
		unpacker:      unpacker,
		home:          ports.Home,
		broker:        ports.Broker,
		contract:      contract.New(timer, replays, ledger, ports.Identifiers),
		inflight:      inflight.New(ports.State),
		continuations: continuation.New(timer),
		decorations:   decoration.New(persist.NewGormAtomic(ports.Stores.Revisions), ports.Signals),
		constraints:   constraint.New(ports.Stores.Constraints),
		hosts:         host.NewTable(),
		handoff:       migrationhost.NewStore(ports.Stores.Migration),
		migrations:    migrationhost.NewTransaction(ports.Storage, ports.Registry.Accepting),
		operations:    ledger,
		statusLines:   logstatus.New(ports.Signals),
		opened:        space.NewSet(),
		bundles:       serve.New(ports.Home, declaration.Decoder(registry.Decode)),
		local:         local.New(ports.Home, ""),
		signals:       ports.Signals,
		logger:        ports.Logger,
		spaces:        ports.Spaces,
		folders:       ports.Folders.Lister,
		threads:       ports.Threads.Reader,
		ignores:       space.NewClearer(ports.Spaces, ports.Folders.Lister, ports.Folders.Ignore),
		stop:          stop,
		stopped:       make(chan struct{}),
	}
	impl.containment = containment.New(timer.Now, impl.crashObserver(context.WithoutCancel(ctx)), impl.afterTrap)
	impl.inspectWith(ports)
	impl.offers, impl.Reviewer = offer.New(unpacker.Catalog, ports.Registry, ports.Logger)
	impl.tools = toolcall.New(replays, &impl.continuations, ports.ToolLimits)
	impl.gate = gate.New(impl.On, impl.refusedWrite)
	impl.errands = courier.New(carrier{engine: impl})
	impl.announcer = announce.New(ports.Identifiers, announce.NewRows(ports.Spaces, ports.Folders.Lister))
	impl.keepers = []courier.Keeper{impl.announcer}
	impl.runWith(ports, timer)
	impl.admissions = interop.NewAdmitter(ports.Registry.Routing, ports.Registry.Approvals.Grants(), impl.serve, impl.countDenial)
	impl.wireImports(ports)
	impl.upgrade = migration.NewUpgrade(ports.Registry, impl.enabled, impl.instances.Opener, impl.migratorFor, impl.inflight, timer, report.NewSlog(ports.Logger))
	impl.timers = schedule.New(timer, schedule.DispatchFunc(impl.dispatch))
	impl.safemode = safemode.NewBooter(ports.State, timer.Now, impl.disableAll, ports.Logger)
	retire := startup.Retiring(ports.Logger, impl.offers.Current, ports.Retirer)
	impl.updateWith(ports, retire)
	impl.startup = startup.New(startup.Ports{
		Home:      ports.Home,
		Logger:    ports.Logger,
		Leftovers: unpacker.Removal,
		Records:   ports.Registry.Records,
		Failing:   ports.Registry.Accepting,
		Installer: bundle.NewBundledUnpacker(ports.Home, declaration.Decoder(registry.Decode), ports.Wasm),
		Enroller:  registry.NewEnroll(ports.Registry, impl.reader, timer.Now, retire),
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

func (e *engine) inspectWith(
	ports wire.Ports,
) {
	e.Surface, e.standing = inspect.New(inspect.Ports{
		Registry:    ports.Registry,
		Containment: e.containment,
		Hosts:       e.hosts,
		StatusLines: e.statusLines,
		Decorations: e.decorations,
		Constraints: e.constraints,
		Cache:       ports.Wasm,
		Broker:      ports.Broker,
		ToolLimits:  ports.ToolLimits,
		SafeMode:    &e.bootBlame,
	})
}

func (e *engine) wireImports(
	ports wire.Ports,
) {
	cover := wiring.Cover(ports)
	e.imports = wiring.Imports(ports, wiring.Parts{
		Gate:        e.gate,
		Operations:  e.operations,
		Constraints: e.constraints,
		Decorations: e.decorations,
		Status:      e.statusLines,
		Handoff:     e.handoff,
		Opener:      e.continuations.Waiter,
		Settler:     e.continuations.Settler,
		Leases:      e.hosts,
		Providers:   e.serve,
		Errands:     e.errands.Sender,
		Denied:      e.countDenial,
	}, cover)
	e.reach = space.NewPruner(ports.Spaces, ports.Folders.Lister, ports.Folders.Ignore, cover, e.constraints, e.decorations)
}

func (e *engine) runWith(
	ports wire.Ports,
	timer clock.Clock,
) {
	e.instances, e.guard = running.New(running.Ports{
		Admit:       e.startable,
		Name:        e.standing.Name,
		Hosts:       e.hosts,
		Reader:      e.unpacker.Reader,
		Wasm:        ports.Wasm,
		Contract:    e.contract,
		Imports:     &e.imports,
		Clock:       timer,
		Reporter:    report.NewSlog(ports.Logger),
		Inflight:    e.inflight,
		Containment: e.containment,
	})
	e.serve = e.signalling(e.instances.Serve)
}

func (e *engine) updateWith(
	ports wire.Ports,
	retire func(ctx context.Context, held *registry.Record, next registry.Offer) error,
) {
	e.Intake, e.recovery = update.New(update.Ports{
		Registry:    ports.Registry,
		Unpacker:    e.unpacker,
		Offers:      e.offers,
		Upgrade:     e.upgrade,
		StatusLines: e.statusLines,
		Logger:      ports.Logger,
		Retire:      retire,
		Exclusively: e.exclusively,
		Drain:       e.Drain,
		Start:       e.startIfLive,
		Refresh:     e.refresh,
		Reactivate:  e.reactivate,
		Announce:    e.announce,
	})
}

func (e *engine) startable(
	id domainextension.ID,
) error {
	if e.closed.Load() || !e.enabled(id) {
		return e.offError(id)
	}
	return nil
}

func (e *engine) refresh(
	id domainextension.ID,
) error {
	e.announce(id)
	if !e.enabled(id) || e.standing.Crashed(id) {
		return nil
	}
	return e.register(id)
}

func (e *engine) runBackground(
	ctx context.Context,
	timers schedule.Timers,
	errands courier.Courier,
) {
	defer close(e.stopped)
	var background sync.WaitGroup
	background.Go(func() { timers.Runner.Run(ctx) })
	background.Go(func() { errands.Runner.Run(ctx) })
	background.Wait()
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

const offReason = "%s is off"

func (e *engine) countDenial(
	id domainextension.ID,
) {
	e.containment.Runner.Denied(id)
}

func (e *engine) refusedWrite(
	id domainextension.ID,
) error {
	return verdict.Off{Reason: fmt.Sprintf(offReason, e.standing.Name(id))}
}

func (e *engine) offError(
	id domainextension.ID,
) error {
	return fault.Unavailable{Reason: fmt.Sprintf(offReason, e.standing.Name(id))}
}

func (e *engine) Display(
	id domainextension.ID,
) (
	name string,
	enabled bool,
) {
	return e.registry.Reading.Display(id)
}

func (e *engine) Local() local.Local {
	return e.local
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

func (e *engine) signalling(
	next supplier.Router,
) supplier.Router {
	return func(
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
		result, err = next(ctx, provider, lane, iface, function, args, built, chain)
		e.ended(ctx, provider, err)
		return result, err
	}
}
