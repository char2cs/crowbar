package extension

import (
	"context"
	"log/slog"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist"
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
	incoming      *bundle.Incoming
	wasm          Wasm
	broker        *broker.Broker
	contract      *contract.Contract
	containment   *containment.Containment
	inflight      *containment.Inflight
	safemode      *containment.SafemodeBoot
	bootBlame     atomic.Pointer[SafeMode]
	continuations *continuation.Table
	timers        *schedule.Timers
	decorations   *decoration.Store
	constraints   *constraint.Store
	hosts         *hosts
	handoff       *migrationhost.Store
	migrations    *migrationhost.Transaction
	operations    *operationLedger
	opened        *openSpaces
	imports       contract.ImportPorts
	clock         wallClock
	reporter      *pool.SlogReporter
	logger        *slog.Logger
	spaces        port.SpaceReader
	ignores       ignoreClearer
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
	clock := newWallClock()
	handoff := migrationhost.NewStore(ports.Stores.Migration)
	unpacker := bundle.NewUnpacker(ports.Home, specDecoder(registry.Decode), ports.Wasm)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	extension = &Extension{
		registry:      ports.Registry,
		reader:        registry.NewReader(unpacker),
		unpacker:      unpacker,
		home:          ports.Home,
		bundled:       ports.Bundled,
		bundles:       bundle.NewServer(ports.Home, specDecoder(registry.Decode)),
		incoming:      bundle.NewIncoming(ports.Home, ports.Logger),
		wasm:          ports.Wasm,
		broker:        ports.Broker,
		contract:      contract.New(clock, idempotency.New(ports.Stores.Idempotency, clock)),
		containment:   containment.New(clock.Now),
		inflight:      containment.NewInflight(ports.State),
		continuations: continuation.New(clock),
		decorations:   decoration.New(persist.NewGormAtomic(ports.Stores.Revisions), ports.Signals),
		constraints:   constraint.New(ports.Stores.Constraints),
		hosts:         newHosts(),
		handoff:       handoff,
		migrations:    migrationhost.NewTransaction(handoff),
		operations:    newOperationLedger(ports.Operations.Starter, ports.Operations.Finisher),
		opened:        newOpenSpaces(),
		clock:         clock,
		reporter:      pool.NewSlogReporter(ports.Logger),
		logger:        ports.Logger,
		spaces:        ports.Spaces,
		ignores:       ignoreClearer{spaces: ports.Spaces, lister: ports.Folders.Lister, ignore: ports.Folders.Ignore},
		stop:          stop,
		stopped:       make(chan struct{}),
	}
	extension.imports = extension.importPorts(ports)
	extension.timers = schedule.New(clock, scheduleDispatcher{extension: extension})
	extension.safemode = containment.NewSafemodeBoot(ports.State, clock.Now, safemodeDisabler{extension: extension})
	go extension.runTimers(background)
	return extension
}

func (e *Extension) runTimers(
	ctx context.Context,
) {
	defer close(e.stopped)
	e.timers.Run(ctx)
}
