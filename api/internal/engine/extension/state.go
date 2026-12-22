package extension

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

const (
	activatedEvent  = "extension.activated"
	enableFailure   = "extension: enable %s: %w"
	disableFailure  = "extension: disable %s: %w"
	scheduleFailure = "extension: schedule of %s: %w"
	activateWarning = "extension: activation failed"
	notInstalled    = "extension %s"
)

func (e *engine) Enable(
	ctx context.Context,
	id domainextension.ID,
) error {
	if e.enabled(id) {
		return nil
	}
	if err := e.declare(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.approveListed(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.registry.Powering.Enable(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.register(id); err != nil {
		return errors.Join(fmt.Errorf(enableFailure, id, err), e.registry.Powering.Disable(ctx, id))
	}
	e.activate(ctx, id)
	return nil
}

func (e *engine) Disable(
	ctx context.Context,
	id domainextension.ID,
) error {
	name := e.displayName(id)
	if err := e.registry.Powering.Disable(ctx, id); err != nil {
		return fmt.Errorf(disableFailure, id, err)
	}
	return e.teardown(ctx, id, name, e.Drain)
}

func (e *engine) teardown(
	ctx context.Context,
	id domainextension.ID,
	name string,
	stop func(context.Context, domainextension.ID) error,
) error {
	e.timers.Registrar.Unregister(id)
	stopped := stop(ctx, id)
	e.continuations.Closer.Disable(id, name)
	return errors.Join(
		stopped,
		e.operations.End(ctx, id, name),
		e.decorations.DeleteExtension(ctx, id),
		e.constraints.DropExtension(ctx, id.String()),
		e.ignores.Clear(ctx, id),
	)
}

func (e *engine) Restart(
	id domainextension.ID,
) {
	e.restart(context.Background(), id)
}

func (e *engine) restart(
	ctx context.Context,
	id domainextension.ID,
) {
	if !e.revive(ctx, id) {
		return
	}
	e.activate(ctx, id)
}

func (e *engine) revive(
	ctx context.Context,
	id domainextension.ID,
) (
	revived bool,
) {
	e.crashing.Lock()
	defer e.crashing.Unlock()
	crashed := e.crashed(id)
	e.containment.Runner.Restart(id)
	if !crashed || !e.enabled(id) {
		return false
	}
	if err := e.register(id); err != nil {
		e.logger.WarnContext(ctx, activateWarning, "extension", id, "error", err)
	}
	return true
}

func (e *engine) declare(
	ctx context.Context,
	id domainextension.ID,
) error {
	held, err := e.registry.Records.Find(ctx, id)
	if err != nil {
		return err
	}
	if held == nil {
		return fault.NotFound{What: fmt.Sprintf(notInstalled, id)}
	}
	unpacked := unpack.Result{ID: id, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offer, _, _, err := e.reader.Read(unpacked)
	if err != nil {
		return err
	}
	return e.registry.Installing.Declare(offer)
}

func (e *engine) approveListed(
	ctx context.Context,
	id domainextension.ID,
) error {
	return e.registry.Approvals.Grants().TurnOn(ctx, registry.Turn{
		Extension: id,
		Decision:  registry.Decision{At: e.clock.Now()},
		Providers: e.providers(id),
	})
}

func (e *engine) providers(
	id domainextension.ID,
) (
	ready []string,
) {
	for _, ref := range e.registry.Routing.Uses(id) {
		provision, err := e.registry.Routing.Route(ref)
		if err == nil {
			ready = append(ready, provision.Interface)
		}
	}
	return ready
}

func (e *engine) register(
	id domainextension.ID,
) error {
	entry, found := e.entry(id)
	if !found {
		return nil
	}
	entries := make([]schedule.Entry, 0, len(entry.Contributions.Schedule))
	for _, declared := range entry.Contributions.Schedule {
		every, err := time.ParseDuration(declared.Every)
		if err != nil {
			return fmt.Errorf(scheduleFailure, id, err)
		}
		entries = append(entries, schedule.Entry{ID: declared.ID, Every: every})
	}
	return e.timers.Registrar.Register(id, entries)
}

func (e *engine) activate(
	ctx context.Context,
	id domainextension.ID,
) {
	if err := e.Announce(ctx, id, "", activatedEvent, signalPayload); err != nil {
		e.logger.WarnContext(ctx, activateWarning, "extension", id, "error", err)
	}
}

func (e *engine) scope(
	ctx context.Context,
	spaceID string,
) (
	call scope.ContextCall,
	err error,
) {
	held, err := e.spaces.Get(ctx, spaceID)
	if err != nil {
		return call, err
	}
	return scope.ContextCall{ContextScope: scope.ContextScope{SpaceID: held.ID, SpaceRoot: held.Root}}, nil
}

func (e *engine) entry(
	id domainextension.ID,
) (
	found registry.Entry,
	enabled bool,
) {
	entries := e.registry.Cataloguing.Contributions().Entries
	index := slices.IndexFunc(entries, func(held registry.Entry) bool {
		return held.ID == id.String()
	})
	if index < 0 {
		return found, false
	}
	return entries[index], true
}

func (e *engine) enabled(
	id domainextension.ID,
) bool {
	_, enabled := e.entry(id)
	return enabled
}

func (e *engine) Health(
	id domainextension.ID,
) (
	held domainhealth.Health,
) {
	status := e.containment.Status.Status(id)
	held.State = domainhealth.State(status.State)
	if status.State == crash.StateHealthy {
		return held
	}
	held.Reason = status.Reason
	if status.State == crash.StateBackoff {
		held.RetryAt = status.RetryAt
	}
	return held
}

func (e *engine) displayName(
	id domainextension.ID,
) string {
	entry, enabled := e.entry(id)
	if !enabled || entry.Name == "" {
		return id.String()
	}
	return entry.Name
}

func (e *engine) Grants(
	ctx context.Context,
	id domainextension.ID,
) (
	grants []registry.Grant,
	err error,
) {
	return e.registry.Approvals.Grants().List(ctx, id)
}

func (e *engine) Admits(
	ctx context.Context,
	subscriber domainextension.ID,
	name string,
) (
	admitted bool,
	err error,
) {
	return e.admissions.Admits(ctx, subscriber, name)
}

func (e *engine) Approve(
	ctx context.Context,
	grantID string,
	decision registry.Decision,
) error {
	return e.registry.Approvals.Grants().Approve(ctx, grantID, decision)
}

func (e *engine) Revoke(
	ctx context.Context,
	grantID string,
	decision registry.Decision,
) error {
	id, err := e.registry.Approvals.Grants().Owner(grantID)
	if err != nil {
		return err
	}
	if err = e.registry.Approvals.Grants().Revoke(ctx, grantID, decision); err != nil {
		return err
	}
	return errors.Join(e.Drain(ctx, id), e.pruneReach(ctx, id, grantID))
}

func (e *engine) pruneReach(
	ctx context.Context,
	id domainextension.ID,
	grantID string,
) error {
	listed, err := e.registry.Approvals.Grants().List(ctx, id)
	if err != nil {
		return err
	}
	revokedFiles := slices.ContainsFunc(listed, func(held registry.Grant) bool {
		reads := held.Capability == registry.FSReadCapability || held.Capability == registry.FSReadWriteCapability
		return reads && held.ID() == grantID
	})
	if !revokedFiles {
		return nil
	}
	return e.reach.Prune(ctx, id)
}

func (e *engine) Open(
	id domainextension.ID,
	rel string,
) (
	*os.File,
	error,
) {
	return e.bundles.Open(id, rel)
}

func (e *engine) UIDigest(
	id domainextension.ID,
) (
	digest map[string]string,
	err error,
) {
	return e.bundles.UIDigest(id)
}

func (e *engine) Installed() []domainextension.ID {
	return e.registry.Reading.Installed()
}

func (e *engine) Settings(
	id domainextension.ID,
) []registry.Setting {
	return e.registry.Contributing.Settings(id)
}

func (e *engine) SafeMode() health.SafeMode {
	held := e.bootBlame.Load()
	if held == nil {
		return health.SafeMode{}
	}
	return health.SafeMode{Active: held.Active, Blamed: slices.Clone(held.Blamed)}
}

func (e *engine) keepBlame(
	blamed []domainextension.ID,
) {
	e.bootBlame.Store(&health.SafeMode{Active: len(blamed) > 0, Blamed: slices.Clone(blamed)})
}

const cacheFailure = "extension: status of %s: compile cache: %w"

func (e *engine) Status(
	id domainextension.ID,
) (
	status health.Status,
	err error,
) {
	entries, err := e.cache.CacheEntries()
	if err != nil {
		return status, fmt.Errorf(cacheFailure, id, err)
	}
	counters := e.containment.Status.Status(id).Counters
	status = health.Status{
		Calls:        counters.Calls,
		Timeouts:     counters.Timeouts,
		Crashes:      counters.Crashes,
		CacheEntries: entries,
		LastLimit:    string(counters.LastLimit),
	}
	status.P50, status.P95 = e.containment.Status.Latency(id)
	status.Instances, status.Memory = e.hosts.Usage(id)
	return status, nil
}

func coverOf(
	ports wire.Ports,
) constraintport.ConstraintsCover {
	return ownership.NewCover(ownership.CoverPorts{
		Paths:       ownership.NewPaths(),
		Allocations: ports.Folders.Allocations,
		Grants:      ports.Registry.Approvals.Grants(),
		Spaces:      ports.Spaces,
		Home:        ports.UserHome,
		CrowbarHome: ports.CrowbarHome,
	})
}

func (e *engine) importPorts(
	ports wire.Ports,
	cover constraintport.ConstraintsCover,
) (
	wired contract.ImportPorts,
) {
	declared := declaration.New(ports.Registry.Declared)
	return contract.ImportPorts{
		Folders:     folderImports(ports, cover),
		Threads:     threadImports(ports),
		Operations:  operationImports(ports, e.operations),
		Storage:     ports.Storage,
		Constraints: constraintport.ConstraintsPorts{Store: e.constraints, Cover: cover, Declared: declared},
		Decorations: decorationhost.DecorationsPorts{Store: e.decorations, Cover: cover, Declared: declared},
		Broker:      ports.Broker,
		Random:      rand.Reader,
		Logger:      ports.Logger,
		Status:      loghost.NewLogStatuses(),
		Handoff:     e.handoff,
		Hosts:       ports.Registry.Contributing,
		Settings:    ports.Settings,
		Emitter:     ports.Emitter,
		EmitAtomic:  supplier.NewAtomic(ports.Stores.Revisions),
		Schemas:     declared,
		Opener:      e.continuations.Waiter,
		Settler:     e.continuations.Settler,
		Grants:      ports.Registry.Approvals.Grants(),
		Leases:      e.hosts,
		Allocations: ports.Folders.Allocated,
		Templates:   ports.Registry.Contributing,
		Directory:   ports.Registry.Routing,
		Providers:   supplier.Router(e.serve),
	}
}

func folderImports(
	ports wire.Ports,
	cover constraintport.ConstraintsCover,
) folderport.FoldersPorts {
	return folderport.FoldersPorts{
		Lister:      ports.Folders.Lister,
		Writer:      ports.Folders.Writer,
		Ignore:      ports.Folders.Ignore,
		Icons:       ports.Folders.Icons,
		Allocator:   ports.Folders.Allocator,
		Threads:     ports.Threads.Reader,
		Mover:       ports.Threads.Mover,
		Spaces:      ports.Spaces,
		Paths:       ownership.NewPaths(),
		Allocations: ports.Folders.Allocations,
		CrowbarHome: ports.CrowbarHome,
		Cover:       cover,
	}
}

func threadImports(
	ports wire.Ports,
) threadport.ThreadsPorts {
	return threadport.ThreadsPorts{
		Creator: ports.Threads.Creator,
		Poster:  ports.Threads.Poster,
		Deleter: ports.Threads.Deleter,
		Chain:   threadport.NewThreadDepths(),
	}
}

func operationImports(
	ports wire.Ports,
	ledger supplier.Ledger,
) operationport.OperationsPorts {
	return operationport.OperationsPorts{
		Starter:  ledger,
		Lease:    ports.Operations.Lease,
		Cancel:   ports.Operations.Cancel,
		Finisher: ledger,
	}
}
