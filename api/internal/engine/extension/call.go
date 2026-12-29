package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	announceFailure = "extension: announce %s to %s in space %s: %w"
	spaceSeparator  = "/"
	signalPayload   = "{}"
	targetSeparator = "/"
	jobPlace        = " in "
	maxWait         = time.Duration(math.MaxInt64)
	unexpectedTool  = "guest returned an unexpected tool outcome"
	decodeWaitError = "extension: decode awaited result: %w"

	encodeResultError = "extension: encode tool result: %w"
	keySeparator      = "/"
	readWaitError     = "extension: tool wait of agent %s: %w"
)

func (e *engine) Action(
	ctx context.Context,
	id domainextension.ID,
	action string,
	source event.Origin,
	call scope.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.Demand{Lane: pool.User, Kind: action}), e.standard)
	if err != nil {
		return result, err
	}
	return exports.Action(ctx, action, e.contract.Action(call, source), values)
}

func (e *engine) Prepare(
	ctx context.Context,
	id domainextension.ID,
	action string,
	source event.Origin,
	call scope.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.Demand{Lane: pool.User, Kind: action}), e.standard)
	if err != nil {
		return result, err
	}
	return exports.Prepare(ctx, action, e.contract.Action(call, source), values)
}

func (e *engine) Slot(
	ctx context.Context,
	id domainextension.ID,
	surface string,
	calls []scope.ContextCall,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.Demand{Lane: pool.Slot, Kind: surface}), e.pulled)
	if err != nil {
		return nil, err
	}
	builts := make([]model.Context, 0, len(calls))
	for _, call := range calls {
		built, slotErr := e.contract.Slot(call)
		if slotErr != nil {
			return nil, slotErr
		}
		builts = append(builts, built)
	}
	return exports.Slot(ctx, surface, builts)
}

func (e *engine) Tool(
	ctx context.Context,
	id domainextension.ID,
	name string,
	args string,
	provider string,
	call scope.ContextCall,
) (
	result wittypes.ToolResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.Demand{Lane: pool.User, Kind: name}), e.standard)
	if err != nil {
		return result, err
	}
	built, err := e.contract.Tool(call, provider)
	if err != nil {
		return result, err
	}
	run := func(
		ctx context.Context,
	) (
		wittypes.ToolResult,
		error,
	) {
		outcome, err := exports.McpCall(ctx, name, args, built)
		if err != nil {
			return wittypes.ToolResult{}, err
		}
		return e.settleTool(ctx, outcome, provider)
	}
	if call.IdempotencyKey == "" {
		return run(ctx)
	}
	key := idempotency.Key(id.String() + keySeparator + name + keySeparator + call.IdempotencyKey.String())
	return e.once(ctx, key, run)
}

func (e *engine) once(
	ctx context.Context,
	key idempotency.Key,
	run func(ctx context.Context) (wittypes.ToolResult, error),
) (
	result wittypes.ToolResult,
	err error,
) {
	kept, err := e.replays.Call(ctx, key, func(
		ctx context.Context,
	) (
		[]byte,
		error,
	) {
		ran, err := run(ctx)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(ran)
		if err != nil {
			return nil, fmt.Errorf(encodeResultError, err)
		}
		return encoded, nil
	})
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(kept, &result); err != nil {
		return result, fmt.Errorf(decodeWaitError, err)
	}
	return result, nil
}

func (e *engine) Event(
	ctx context.Context,
	id domainextension.ID,
	eventID string,
	name string,
	payload string,
	call scope.ContextCall,
) error {
	return e.deliver(ctx, id, host.CallRoute(pool.Demand{Lane: pool.Background, Kind: name}), eventID, name, payload, call)
}

func (e *engine) Signal(
	ctx context.Context,
	id domainextension.ID,
	name string,
	target string,
	payload string,
	call scope.ContextCall,
) error {
	return e.deliver(ctx, id, host.CoalesceRoute(name+targetSeparator+target), "", name, payload, call)
}

func (e *engine) deliver(
	ctx context.Context,
	id domainextension.ID,
	delivery host.Route,
	eventID string,
	name string,
	payload string,
	call scope.ContextCall,
) error {
	job := name + jobPlace + call.Place()
	if e.containment.Status.Stopped(id, job) {
		return nil
	}
	exports, err := e.exports(ctx, id, delivery, e.job(job))
	if err != nil {
		return err
	}
	built, err := e.contract.Event(call, name)
	if err != nil {
		return err
	}
	return exports.OnEvent(ctx, eventID, name, payload, built)
}

func (e *engine) settleTool(
	ctx context.Context,
	outcome wittypes.ToolOutcome,
	provider string,
) (
	result wittypes.ToolResult,
	err error,
) {
	switch settled := outcome.(type) {
	case wittypes.ToolOutcomeDone:
		return settled.Value, nil
	case wittypes.ToolOutcomePending:
		limit, err := e.toolWait(ctx, provider)
		if err != nil {
			return result, err
		}
		return e.awaitTool(ctx, settled.Value, limit)
	}
	return result, fault.Failed{Reason: unexpectedTool}
}

func (e *engine) toolWait(
	ctx context.Context,
	provider string,
) (
	limit time.Duration,
	err error,
) {
	limits, err := e.toolLimits.List(ctx)
	if err != nil {
		return 0, fmt.Errorf(readWaitError, provider, err)
	}
	for _, held := range limits {
		if held.ProviderID == provider && held.Wait > 0 {
			return held.Wait, nil
		}
	}
	return maxWait, nil
}

func (e *engine) awaitTool(
	ctx context.Context,
	waitID string,
	limit time.Duration,
) (
	result wittypes.ToolResult,
	err error,
) {
	encoded, err := e.continuations.Waiter.Await(ctx, waitID, limit)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(encoded, &result); err != nil {
		return result, fmt.Errorf(decodeWaitError, err)
	}
	return result, nil
}

func (e *engine) exports(
	ctx context.Context,
	id domainextension.ID,
	delivery host.Route,
	run host.Runner,
) (
	exports exporter.Exports,
	err error,
) {
	started, err := e.host(ctx, id)
	if err != nil {
		return nil, err
	}
	return e.contract.Exports(host.NewInstance(id, started.Pool, delivery, run), id, e.displayName(id)), nil
}

func (e *engine) Pending(
	owner domainextension.ID,
	timeout time.Duration,
	onTimeout []byte,
	topic string,
) string {
	return e.continuations.Waiter.Pending(owner, timeout, onTimeout, topic)
}

func (e *engine) Complete(
	owner domainextension.ID,
	waitID string,
	value []byte,
) error {
	return e.continuations.Settler.Complete(owner, waitID, value)
}

func (e *engine) Fail(
	owner domainextension.ID,
	waitID string,
	reason string,
) error {
	return e.continuations.Settler.Fail(owner, waitID, reason)
}

const crashAction = "crash"

func (e *engine) Crash(
	ctx context.Context,
	id domainextension.ID,
) error {
	_, err := e.standard(ctx, id, requestCrash)
	if !errors.Is(err, fault.ErrFailed) {
		return err
	}
	return nil
}

func requestCrash(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, &crash.Error{Action: crashAction, Cause: fmt.Errorf("extension: %s requested", crashAction)}
}

func (e *engine) RenameAction(
	owner domainextension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.Actions.RenameAction(owner)
}

func (e *engine) RetryAction(
	owner domainextension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.Actions.RetryAction(owner)
}

func (e *engine) HeldAction(
	owner domainextension.ID,
	action string,
) bool {
	return e.registry.Actions.HeldAction(owner, action)
}

func (e *engine) SpaceOpened(
	spaceID string,
) {
	e.opened.Add(spaceID)
	e.timers.Opened.Open(schedule.Subject{SpaceID: spaceID})
}

func (e *engine) SpaceClosed(
	ctx context.Context,
	spaceID string,
) error {
	e.opened.Remove(spaceID)
	e.timers.Opened.Close(schedule.Subject{SpaceID: spaceID})
	return e.decorations.CloseSpace(ctx, spaceID)
}

func (e *engine) ThreadOpened(
	id thread.ID,
) {
	e.timers.Opened.Open(schedule.Subject{ThreadID: id})
}

func (e *engine) ThreadClosed(
	id thread.ID,
) {
	e.timers.Opened.Close(schedule.Subject{ThreadID: id})
}

func (e *engine) CallIn(
	ctx context.Context,
	spaceID string,
) (
	call scope.ContextCall,
	err error,
) {
	held, err := e.spaces.Get(ctx, spaceID)
	if err != nil {
		return call, fmt.Errorf("extension: read space %s: %w", spaceID, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	return call, nil
}

func (e *engine) Advance(
	space string,
) uint64 {
	revision, err := e.decorations.Advance(context.Background(), space)
	if err != nil {
		e.logger.Error("extension: advance slot revision", slog.String("space", space), slog.Any("error", err))
		return 0
	}
	return revision
}

func (e *engine) CloseSpace(
	ctx context.Context,
	space string,
) error {
	return e.decorations.CloseSpace(ctx, space)
}

func (e *engine) DeleteTarget(
	ctx context.Context,
	space string,
	kind string,
	id string,
) error {
	return e.decorations.DeleteTarget(ctx, space, subject.Target{Kind: subject.TargetKind(kind), ID: id})
}

func (e *engine) Tools(
	id domainextension.ID,
) []registry.ToolDefinition {
	return e.registry.Cataloguing.Tools(id)
}

func (e *engine) Catalogue() registry.Catalogue {
	return e.registry.Routing.Catalogue()
}

func (e *engine) Decorations(
	ctx context.Context,
	spaceID string,
) (
	snapshot stored.Snapshot,
	err error,
) {
	return e.decorations.Snapshot(ctx, spaceID)
}

func (e *engine) Constraints(
	ctx context.Context,
	owner domainextension.ID,
	folder string,
) (
	rules []constraint.Rule,
	err error,
) {
	return e.constraints.Constraints(ctx, owner.String(), folder)
}

func (e *engine) ConstraintsByFolder(
	ctx context.Context,
	owner domainextension.ID,
) (
	rules map[string][]constraint.Rule,
	err error,
) {
	return e.constraints.ByFolder(ctx, owner.String())
}

func (e *engine) Contributions() registry.Snapshot {
	return e.registry.Cataloguing.Contributions()
}

func (e *engine) Announce(
	ctx context.Context,
	id domainextension.ID,
	eventID string,
	name string,
	payload string,
) error {
	if !e.enabled(id) {
		return nil
	}
	var failures []error
	for _, spaceID := range e.opened.List() {
		if err := e.announceIn(ctx, spaceID, id, eventID, name, payload); err != nil {
			failures = append(failures, fmt.Errorf(announceFailure, name, id, spaceID, err))
		}
	}
	return errors.Join(failures...)
}

func (e *engine) announceIn(
	ctx context.Context,
	spaceID string,
	id domainextension.ID,
	eventID string,
	name string,
	payload string,
) error {
	call, err := e.scope(ctx, spaceID)
	if problem.CodeOf(err) == problem.NotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if eventID != "" {
		call.IdempotencyKey, err = idempotency.NewKey(eventID + spaceSeparator + spaceID)
	}
	if err != nil {
		return err
	}
	return e.Event(ctx, id, eventID, name, payload, call)
}
