package extension

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	enableFailure   = "extension: enable %s: %w"
	disableFailure  = "extension: disable %s: %w"
	scheduleFailure = "extension: schedule of %s: %w"
	activateWarning = "extension: activation failed"
	notInstalled    = "extension %s"
)

func (e *engine) Enable(
	ctx context.Context,
	id domainextension.ID,
	decision registry.Decision,
) error {
	turnedOn := false
	err := e.exclusively(ctx, id, func() (err error) {
		turnedOn, err = e.turnOn(ctx, id, decision)
		return err
	})
	if err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if !turnedOn || e.standing.Crashed(id) {
		return nil
	}
	if err := e.register(id); err != nil {
		return errors.Join(fmt.Errorf(enableFailure, id, err), e.registry.Powering.Disable(ctx, id))
	}
	e.activate(id)
	e.started(ctx, id)
	return nil
}

func (e *engine) turnOn(
	ctx context.Context,
	id domainextension.ID,
	decision registry.Decision,
) (
	turnedOn bool,
	err error,
) {
	if e.enabled(id) {
		return false, nil
	}
	if err = e.declare(ctx, id); err != nil {
		return false, err
	}
	if err = e.approveListed(ctx, id, decision); err != nil {
		return false, err
	}
	if err = e.powerOn(ctx, id, e.registry.Powering.Disable); err != nil {
		e.registry.Records.Explain(id, err.Error())
		return false, err
	}
	return true, nil
}

func (e *engine) Disable(
	ctx context.Context,
	id domainextension.ID,
) error {
	name := e.standing.Name(id)
	if err := e.registry.Powering.Disable(ctx, id); err != nil {
		return fmt.Errorf(disableFailure, id, err)
	}
	return e.teardown(ctx, id, name, e.Drain, e.withdraw)
}

func (e *engine) teardown(
	ctx context.Context,
	id domainextension.ID,
	name string,
	stop func(context.Context, domainextension.ID) error,
	withdraw func(context.Context, domainextension.ID) error,
) error {
	e.timers.Registrar.Unregister(id)
	stopped := stop(ctx, id)
	e.continuations.Closer.Disable(id, name)
	return errors.Join(stopped, e.gate.Clear(func() error {
		return errors.Join(
			e.statusLines.Clear(ctx, id),
			e.operations.End(ctx, id, name),
			withdraw(ctx, id),
			e.ignores.Clear(ctx, id),
		)
	}))
}

func (e *engine) withdraw(
	ctx context.Context,
	id domainextension.ID,
) error {
	return errors.Join(
		e.decorations.DeleteExtension(ctx, id),
		e.constraints.DropExtension(ctx, id.String()),
	)
}

func keepShown(
	context.Context,
	domainextension.ID,
) error {
	return nil
}

func (e *engine) Restart(
	id domainextension.ID,
) {
	if e.revive(context.Background(), id) {
		e.activate(id)
		e.started(context.Background(), id)
		return
	}
	if e.enabled(id) {
		e.redeliver(context.Background(), id)
	}
}

func (e *engine) revive(
	ctx context.Context,
	id domainextension.ID,
) (
	revived bool,
) {
	e.crashing.Lock()
	defer e.crashing.Unlock()
	held := e.containment.Status.Status(id)
	e.containment.Runner.Restart(id)
	if !e.enabled(id) {
		return false
	}
	if held.State != crash.StateCrashed {
		return len(held.Stopped) > 0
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
	offer, _, _, err := e.reader.Read(currentPackage(held))
	if err != nil {
		return err
	}
	return e.registry.Installing.Declare(ctx, offer)
}

func currentPackage(
	held *registry.Record,
) unpack.Result {
	return unpack.Result{ID: held.ID, Version: held.Current.Version.String(), Digest: held.Current.Digest}
}

func (e *engine) approveListed(
	ctx context.Context,
	id domainextension.ID,
	decision registry.Decision,
) error {
	return e.registry.Approvals.Grants().TurnOn(ctx, registry.Turn{
		Extension: id,
		Decision:  decision,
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
	entry, found := e.standing.Find(id)
	if !found {
		return nil
	}
	entries := make([]schedule.Entry, 0, len(entry.Contributions.Schedule))
	for _, declared := range entry.Contributions.Schedule {
		every, err := time.ParseDuration(declared.Every)
		if err != nil {
			return fmt.Errorf(scheduleFailure, id, err)
		}
		entries = append(entries, schedule.Entry{ID: declared.ID, Every: every, While: declared.While})
	}
	return e.timers.Registrar.Register(id, entries)
}

func (e *engine) activate(
	id domainextension.ID,
) {
	opened := e.opened.List()
	errands := make([]courier.Errand, 0, len(opened))
	for _, spaceID := range opened {
		errands = append(errands, courier.Errand{Extension: id, Event: event.ExtensionActivated.String(), SpaceID: spaceID})
	}
	e.errands.Sender.Send(errands...)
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

func (e *engine) enabled(
	id domainextension.ID,
) bool {
	_, enabled := e.standing.Find(id)
	return enabled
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
	id, _, err := registry.ParseGrantID(grantID)
	if err != nil {
		return err
	}
	if err = e.registry.Approvals.Grants().Revoke(ctx, grantID, decision); err != nil {
		return err
	}
	drained := errors.Join(e.Drain(ctx, id), e.pruneReach(ctx, id, grantID))
	e.redeliver(context.WithoutCancel(ctx), id)
	return drained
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

func (e *engine) keepBlame(
	blamed []domainextension.ID,
) {
	e.bootBlame.Store(&health.SafeMode{Active: len(blamed) > 0, Blamed: slices.Clone(blamed)})
}

func wrapRemoval(
	id domainextension.ID,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(removeFailure, id, err)
}
