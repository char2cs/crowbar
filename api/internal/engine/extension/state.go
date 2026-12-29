package extension

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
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
	enableFailure     = "extension: enable %s: %w"
	disableFailure    = "extension: disable %s: %w"
	scheduleFailure   = "extension: schedule of %s: %w"
	activateWarning   = "extension: activation failed"
	notInstalled      = "extension %s"
	limitsFailure     = "extension: tool limits for %s: %w"
	waitingFailure    = "extension: waiting update of %s: %w"
	unreadableCurrent = "extension: current version cannot be read, treated as declaring nothing"
)

func (e *engine) Enable(
	ctx context.Context,
	id domainextension.ID,
	decision registry.Decision,
) error {
	turnedOn := false
	err := e.exclusively(id, func() (err error) {
		turnedOn, err = e.turnOn(ctx, id, decision)
		return err
	})
	if err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if !turnedOn || e.crashed(id) {
		return nil
	}
	if err := e.register(id); err != nil {
		return errors.Join(fmt.Errorf(enableFailure, id, err), e.registry.Powering.Disable(ctx, id))
	}
	e.activate(id)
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
	name := e.displayName(id)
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
	if !e.revive(context.Background(), id) {
		return
	}
	e.activate(id)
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
	held.Reason = status.Reason
	for _, name := range slices.Sorted(maps.Keys(status.Stopped)) {
		held.Stopped = append(held.Stopped, domainhealth.StoppedJob{Name: name, Reason: status.Stopped[name]})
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

func (e *engine) LeftOutBy(
	ctx context.Context,
	id domainextension.ID,
) (
	by []tool.Limits,
	err error,
) {
	limits, err := e.toolLimits.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(limitsFailure, id, err)
	}
	return registry.NewToolServers(e.registry).LeftOut(ctx, id, limits)
}

func (e *engine) KeychainAvailable(
	ctx context.Context,
) (
	available bool,
	err error,
) {
	if err = ctx.Err(); err != nil {
		return false, fmt.Errorf("extension: keychain state: %w", err)
	}
	return e.broker.Secrets.Available()
}

func (e *engine) StatusLines(
	id domainextension.ID,
) (
	lines []notice.StatusLine,
) {
	for _, line := range e.statusLines.Lines(id) {
		lines = append(lines, line.Named())
	}
	return lines
}

func (e *engine) Facts(
	id domainextension.ID,
) notice.Facts {
	return e.statusLines.Facts(id).Named()
}

func (e *engine) Waiting(
	ctx context.Context,
	id domainextension.ID,
) (
	review notice.Review[registry.Entry],
	found bool,
	err error,
) {
	held, staged, err := e.staged(ctx, id)
	var missing fault.NotFound
	if errors.As(err, &missing) {
		return review, false, nil
	}
	if err != nil {
		return review, false, fmt.Errorf(waitingFailure, id, err)
	}
	offer, ask, _, err := e.offerOf(staged)
	if errors.Is(err, fs.ErrNotExist) || errors.As(err, &missing) {
		return review, false, nil
	}
	if err != nil {
		return review, false, fmt.Errorf(waitingFailure, id, err)
	}
	change, err := e.registry.Approvals.Grants().Pending(ctx, id, ask)
	if err != nil {
		return review, false, fmt.Errorf(waitingFailure, id, err)
	}
	if change.Empty() {
		return review, false, nil
	}
	current, err := e.currentOffer(held)
	if err != nil {
		e.logger.WarnContext(ctx, unreadableCurrent, "extension", id, "error", err)
	}
	review = notice.Review[registry.Entry]{Version: staged.Version, Entry: offer.Entry, Current: current.Entry, Commands: change.Templates, Tools: change.Tools}
	review.Entry.ID = id.String()
	review.Current.ID = id.String()
	for _, capability := range change.Grants {
		review.Grants = append(review.Grants, string(capability))
	}
	return review, true, nil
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
		DeniedGrants: counters.DeniedGrants,
		LastLimit:    string(counters.LastLimit),
	}
	status.P50, status.P95 = e.containment.Status.Latency(id)
	status.Instances, status.Memory = e.hosts.Usage(id)
	return status, nil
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
