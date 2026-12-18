package extension

import (
	"context"
	"log/slog"
	"sync/atomic"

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
