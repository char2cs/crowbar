package extension

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/cover"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	activatedEvent  = "extension.activated"
	enableFailure   = "extension: enable %s: %w"
	disableFailure  = "extension: disable %s: %w"
	scheduleFailure = "extension: schedule of %s: %w"
	activateWarning = "extension: activation failed"
	notInstalled    = "extension %s"
)

func (e *Extension) Enable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if e.enabled(id) {
		return nil
	}
	if err := e.declare(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.registry.Enable(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.register(id); err != nil {
		return errors.Join(fmt.Errorf(enableFailure, id, err), e.registry.Disable(ctx, id))
	}
	e.activate(ctx, id)
	return nil
}

func (e *Extension) Disable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	name := e.displayName(id)
	if err := e.registry.Disable(ctx, id); err != nil {
		return fmt.Errorf(disableFailure, id, err)
	}
	e.timers.Unregister(id)
	drained := e.Drain(ctx, id)
	e.continuations.Disable(id, name)
	return errors.Join(
		drained,
		e.operations.End(ctx, id, name),
		e.decorations.DeleteExtension(ctx, id),
		e.constraints.DropExtension(ctx, id.String()),
		e.ignores.Clear(ctx, id),
	)
}

func (e *Extension) Restart(
	id domain.ExtensionID,
) {
	e.containment.Restart(id)
}

func (e *Extension) declare(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	held, err := e.registry.Find(ctx, id)
	if err != nil {
		return err
	}
	if held == nil {
		return model.NotFound{What: fmt.Sprintf(notInstalled, id)}
	}
	unpacked := bundle.Unpacked{ID: id, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offer, _, _, err := e.reader.Read(unpacked)
	if err != nil {
		return err
	}
	return e.registry.Declare(offer)
}

func (e *Extension) register(
	id domain.ExtensionID,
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
	return e.timers.Register(id, entries)
}

func (e *Extension) activate(
	ctx context.Context,
	id domain.ExtensionID,
) {
	for _, spaceID := range e.opened.List() {
		call, err := e.scope(ctx, spaceID)
		if err == nil {
			err = e.Event(ctx, id, "", activatedEvent, signalPayload, call)
		}
		if err != nil {
			e.logger.WarnContext(ctx, activateWarning, "extension", id, "space", spaceID, "error", err)
		}
	}
}

func (e *Extension) scope(
	ctx context.Context,
	spaceID string,
) (
	call CallContext,
	err error,
) {
	held, err := e.spaces.Get(ctx, spaceID)
	if err != nil {
		return call, err
	}
	return CallContext{ContextScope: contract.ContextScope{SpaceID: held.ID, SpaceRoot: held.Root}}, nil
}

func (e *Extension) entry(
	id domain.ExtensionID,
) (
	found registry.Entry,
	enabled bool,
) {
	entries := e.registry.Contributions().Entries
	index := slices.IndexFunc(entries, func(held registry.Entry) bool {
		return held.ID == id.String()
	})
	if index < 0 {
		return found, false
	}
	return entries[index], true
}

func (e *Extension) enabled(
	id domain.ExtensionID,
) bool {
	_, enabled := e.entry(id)
	return enabled
}

func (e *Extension) displayName(
	id domain.ExtensionID,
) string {
	entry, enabled := e.entry(id)
	if !enabled || entry.Name == "" {
		return id.String()
	}
	return entry.Name
}

func (e *Extension) Grants(
	ctx context.Context,
	id domain.ExtensionID,
) (
	grants []registry.Grant,
	err error,
) {
	return e.registry.Grants().List(ctx, id)
}

func (e *Extension) Approve(
	ctx context.Context,
	grantID string,
	decision registry.Decision,
) error {
	return e.registry.Grants().Approve(ctx, grantID, decision)
}

func (e *Extension) Revoke(
	ctx context.Context,
	grantID string,
	decision registry.Decision,
) error {
	id, err := e.registry.Grants().Owner(grantID)
	if err != nil {
		return err
	}
	if err = e.registry.Grants().Revoke(ctx, grantID, decision); err != nil {
		return err
	}
	return e.Drain(ctx, id)
}

func (e *Extension) Open(
	id domain.ExtensionID,
	rel string,
) (
	*os.File,
	error,
) {
	return e.bundles.Open(id, rel)
}

func (e *Extension) UIDigest(
	id domain.ExtensionID,
) (
	digest map[string]string,
	err error,
) {
	return e.bundles.UIDigest(id)
}

func (e *Extension) Installed() []domain.ExtensionID {
	return e.registry.Installed()
}

func (e *Extension) Settings(
	id domain.ExtensionID,
) []registry.Setting {
	return e.registry.Settings(id)
}

type SafeMode struct {
	Active bool
	Blamed []domain.ExtensionID
}

func (e *Extension) SafeMode() SafeMode {
	held := e.bootBlame.Load()
	if held == nil {
		return SafeMode{}
	}
	return SafeMode{Active: held.Active, Blamed: slices.Clone(held.Blamed)}
}

func (e *Extension) keepBlame(
	blamed []domain.ExtensionID,
) {
	e.bootBlame.Store(&SafeMode{Active: len(blamed) > 0, Blamed: slices.Clone(blamed)})
}

const cacheFailure = "extension: status of %s: compile cache: %w"

type Status struct {
	Instances    int
	Memory       uint64
	Calls        uint64
	Timeouts     uint64
	Crashes      uint64
	CacheEntries int
	LastLimit    string
	P50          time.Duration
	P95          time.Duration
}

func (e *Extension) Status(
	id domain.ExtensionID,
) (
	status Status,
	err error,
) {
	entries, err := e.wasm.CacheEntries()
	if err != nil {
		return status, fmt.Errorf(cacheFailure, id, err)
	}
	crash := e.containment.Status(id).Counters
	status = Status{
		Calls:        crash.Calls,
		Timeouts:     crash.Timeouts,
		Crashes:      crash.Crashes,
		CacheEntries: entries,
		LastLimit:    string(crash.LastLimit),
	}
	status.P50, status.P95 = e.containment.Latency(id)
	status.Instances, status.Memory = e.hosts.Usage(id)
	return status, nil
}

func (e *Extension) importPorts(
	ports Ports,
) (
	wired contract.ImportPorts,
) {
	declared := declaration.Declared{Registry: ports.Registry}
	cover := contract.NewFolderCover(ports.Folders.Lister)
	return contract.ImportPorts{
		Folders:     folderImports(ports),
		Threads:     threadImports(ports),
		Operations:  operationImports(ports, e.operations),
		Storage:     ports.Storage,
		Constraints: contract.ConstraintsPorts{Store: e.constraints, Cover: cover},
		Decorations: contract.DecorationsPorts{Store: e.decorations, Cover: cover, Panels: declared},
		Broker:      ports.Broker,
		Random:      rand.Reader,
		Logger:      ports.Logger,
		Status:      contract.NewLogStatuses(),
		Handoff:     e.handoff,
		Hosts:       ports.Registry,
		Settings:    ports.Settings,
		Emitter:     ports.Emitter,
		EmitAtomic:  eventAtomic{base: ports.Stores.Revisions},
		Schemas:     declared,
		Opener:      e.continuations,
		Settler:     e.continuations,
		Grants:      ports.Registry.Grants(),
		Leases:      e.hosts,
		Allocations: ports.Folders.Allocated,
		Templates:   ports.Registry,
		Directory:   ports.Registry,
		Providers:   providerRouter{extension: e},
	}
}

func folderImports(
	ports Ports,
) contract.FoldersPorts {
	return contract.FoldersPorts{
		Lister:      ports.Folders.Lister,
		Writer:      ports.Folders.Writer,
		Ignore:      ports.Folders.Ignore,
		Icons:       ports.Folders.Icons,
		Allocator:   ports.Folders.Allocator,
		Threads:     ports.Threads.Reader,
		Mover:       ports.Threads.Mover,
		Spaces:      ports.Spaces,
		Paths:       contract.NewOSPaths(),
		Allocations: ports.Folders.Allocations,
		Grants:      cover.Cover{Grants: ports.Registry.Grants(), Spaces: ports.Spaces},
	}
}

func threadImports(
	ports Ports,
) contract.ThreadsPorts {
	return contract.ThreadsPorts{
		Creator: ports.Threads.Creator,
		Poster:  ports.Threads.Poster,
		Deleter: ports.Threads.Deleter,
		Chain:   contract.NewThreadDepths(),
	}
}

func operationImports(
	ports Ports,
	ledger *operation.Ledger,
) contract.OperationsPorts {
	return contract.OperationsPorts{
		Starter:  ledger,
		Lease:    ports.Operations.Lease,
		Cancel:   ports.Operations.Cancel,
		Finisher: ledger,
	}
}
