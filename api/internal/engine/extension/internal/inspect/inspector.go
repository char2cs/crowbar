package inspect

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	limitsFailure   = "extension: tool limits for %s: %w"
	cacheFailure    = "extension: status of %s: compile cache: %w"
	keychainFailure = "extension: keychain state: %w"
	advanceFailure  = "extension: advance slot revision"
)

type inspector struct {
	ports Ports
}

func (i *inspector) Find(
	id extension.ID,
) (
	found registry.Entry,
	enabled bool,
) {
	entries := i.ports.Registry.Cataloguing.Contributions().Entries
	index := slices.IndexFunc(entries, func(held registry.Entry) bool {
		return held.ID == id.String()
	})
	if index < 0 {
		return found, false
	}
	return entries[index], true
}

func (i *inspector) Name(
	id extension.ID,
) string {
	entry, enabled := i.Find(id)
	if !enabled || entry.Name == "" {
		return id.String()
	}
	return entry.Name
}

func (i *inspector) Crashed(
	id extension.ID,
) bool {
	return i.ports.Containment.Status.Status(id).State == crash.StateCrashed
}

func (i *inspector) On(
	id extension.ID,
) bool {
	return i.ports.Registry.Reading.On(id) && !i.Crashed(id)
}

func (i *inspector) RenameAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return i.ports.Registry.Actions.RenameAction(owner)
}

func (i *inspector) RetryAction(
	owner extension.ID,
) (
	action string,
	declared bool,
) {
	return i.ports.Registry.Actions.RetryAction(owner)
}

func (i *inspector) Catalogue() registry.Catalogue {
	return i.ports.Registry.Routing.Catalogue()
}

func (i *inspector) Decorations(
	ctx context.Context,
	spaceID string,
) (
	snapshot stored.Snapshot,
	err error,
) {
	return i.ports.Decorations.Snapshot(ctx, spaceID)
}

func (i *inspector) Constraints(
	ctx context.Context,
	owner extension.ID,
	folder string,
) (
	rules []constraint.Rule,
	err error,
) {
	return i.ports.Constraints.Constraints(ctx, owner.String(), folder)
}

func (i *inspector) ConstraintsByFolder(
	ctx context.Context,
	owner extension.ID,
) (
	rules map[string][]constraint.Rule,
	err error,
) {
	return i.ports.Constraints.ByFolder(ctx, owner.String())
}

func (i *inspector) Advance(
	space string,
) uint64 {
	revision, err := i.ports.Decorations.Advance(context.Background(), space)
	if err != nil {
		i.ports.Logger.Error(advanceFailure, slog.String("space", space), slog.Any("error", err))
		return 0
	}
	return revision
}

func (i *inspector) CloseSpace(
	ctx context.Context,
	space string,
) error {
	return i.ports.Decorations.CloseSpace(ctx, space)
}

func (i *inspector) DeleteTarget(
	ctx context.Context,
	space string,
	kind string,
	id string,
) error {
	return i.ports.Decorations.DeleteTarget(ctx, space, subject.Target{Kind: subject.TargetKind(kind), ID: id})
}

func (i *inspector) Contributions() registry.Snapshot {
	return i.ports.Registry.Cataloguing.Contributions()
}

func (i *inspector) Settings(
	id extension.ID,
) []registry.Setting {
	return i.ports.Registry.Contributing.Settings(id)
}

func (i *inspector) SafeMode() health.SafeMode {
	held := i.ports.SafeMode.Load()
	if held == nil {
		return health.SafeMode{}
	}
	return health.SafeMode{Active: held.Active, Blamed: slices.Clone(held.Blamed)}
}

func (i *inspector) Installed() []extension.ID {
	return i.ports.Registry.Reading.Installed()
}

func (i *inspector) Health(
	id extension.ID,
) (
	held domainhealth.Health,
) {
	status := i.ports.Containment.Status.Status(id)
	held.State = domainhealth.State(status.State)
	held.Reason = status.Reason
	for _, name := range slices.Sorted(maps.Keys(status.Stopped)) {
		held.Stopped = append(held.Stopped, domainhealth.StoppedJob{Name: name, Reason: status.Stopped[name]})
	}
	return held
}

func (i *inspector) LeftOutBy(
	ctx context.Context,
	id extension.ID,
) (
	by []tool.Limits,
	err error,
) {
	limits, err := i.ports.ToolLimits.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(limitsFailure, id, err)
	}
	return registry.NewToolServers(i.ports.Registry).LeftOut(ctx, id, limits)
}

func (i *inspector) KeychainAvailable(
	ctx context.Context,
) (
	available bool,
	err error,
) {
	if err = ctx.Err(); err != nil {
		return false, fmt.Errorf(keychainFailure, err)
	}
	return i.ports.Broker.Secrets.Available()
}

func (i *inspector) StatusLines(
	id extension.ID,
) (
	lines []notice.StatusLine,
) {
	for _, line := range i.ports.StatusLines.Lines(id) {
		lines = append(lines, line.Named())
	}
	return lines
}

func (i *inspector) Facts(
	id extension.ID,
) notice.Facts {
	return i.ports.StatusLines.Facts(id).Named()
}

func (i *inspector) Status(
	id extension.ID,
) (
	status health.Status,
	err error,
) {
	entries, err := i.ports.Cache.CacheEntries()
	if err != nil {
		return status, fmt.Errorf(cacheFailure, id, err)
	}
	counters := i.ports.Containment.Status.Status(id).Counters
	status = health.Status{
		Calls:        counters.Calls,
		Timeouts:     counters.Timeouts,
		Crashes:      counters.Crashes,
		CacheEntries: entries,
		DeniedGrants: counters.DeniedGrants,
		LastLimit:    string(counters.LastLimit),
	}
	status.P50, status.P95 = i.ports.Containment.Status.Latency(id)
	status.Instances, status.Memory = i.ports.Hosts.Usage(id)
	return status, nil
}
