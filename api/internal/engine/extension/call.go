package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	signalPayload   = "{}"
	maxWait         = time.Duration(math.MaxInt64)
	unexpectedTool  = "guest returned an unexpected tool outcome"
	decodeWaitError = "extension: decode awaited result: %w"
)

func (e *Extension) Action(
	ctx context.Context,
	id domain.ExtensionID,
	action string,
	origin domain.Origin,
	call contract.ContextCall,
	values string,
) (
	result runtime.ActionResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.User), e.standard)
	if err != nil {
		return result, err
	}
	return exports.Action(ctx, action, e.contract.Action(call, origin), values)
}

func (e *Extension) Prepare(
	ctx context.Context,
	id domain.ExtensionID,
	action string,
	origin domain.Origin,
	call contract.ContextCall,
	values string,
) (
	result runtime.ActionResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.User), e.standard)
	if err != nil {
		return result, err
	}
	return exports.Prepare(ctx, action, e.contract.Action(call, origin), values)
}

func (e *Extension) Slot(
	ctx context.Context,
	id domain.ExtensionID,
	surface string,
	calls []contract.ContextCall,
) (
	items [][]runtime.SlotItem,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.Slot), e.pulled)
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

func (e *Extension) Tool(
	ctx context.Context,
	id domain.ExtensionID,
	name string,
	args string,
	provider string,
	call contract.ContextCall,
) (
	result runtime.ToolResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.User), e.standard)
	if err != nil {
		return result, err
	}
	built, err := e.contract.Tool(call, provider)
	if err != nil {
		return result, err
	}
	outcome, err := exports.McpCall(ctx, name, args, built)
	if err != nil {
		return result, err
	}
	return e.settleTool(ctx, outcome)
}

func (e *Extension) Event(
	ctx context.Context,
	id domain.ExtensionID,
	eventID string,
	name string,
	payload string,
	call contract.ContextCall,
) error {
	return e.deliver(ctx, id, host.CallRoute(pool.Background), eventID, name, payload, call)
}

func (e *Extension) Signal(
	ctx context.Context,
	id domain.ExtensionID,
	name string,
	target string,
	payload string,
	call contract.ContextCall,
) error {
	return e.deliver(ctx, id, host.CoalesceRoute(target), "", name, payload, call)
}

func (e *Extension) deliver(
	ctx context.Context,
	id domain.ExtensionID,
	delivery host.Route,
	eventID string,
	name string,
	payload string,
	call contract.ContextCall,
) error {
	exports, err := e.exports(ctx, id, delivery, e.standard)
	if err != nil {
		return err
	}
	built, err := e.contract.Event(call, name)
	if err != nil {
		return err
	}
	return exports.OnEvent(ctx, eventID, name, payload, built)
}

func (e *Extension) settleTool(
	ctx context.Context,
	outcome runtime.ToolOutcome,
) (
	result runtime.ToolResult,
	err error,
) {
	switch settled := outcome.(type) {
	case runtime.ToolOutcomeDone:
		return settled.Value, nil
	case runtime.ToolOutcomePending:
		return e.awaitTool(ctx, settled.Value)
	}
	return result, model.Failed{Reason: unexpectedTool}
}

func (e *Extension) awaitTool(
	ctx context.Context,
	waitID string,
) (
	result runtime.ToolResult,
	err error,
) {
	encoded, err := e.continuations.Await(ctx, waitID, maxWait)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(encoded, &result); err != nil {
		return result, fmt.Errorf(decodeWaitError, err)
	}
	return result, nil
}

func (e *Extension) exports(
	ctx context.Context,
	id domain.ExtensionID,
	delivery host.Route,
	run host.Runner,
) (
	exports *contract.Exports,
	err error,
) {
	started, err := e.host(ctx, id)
	if err != nil {
		return nil, err
	}
	return e.contract.Exports(host.Instance{Id: id, Instances: started.Pool, Route: delivery, Run: run}), nil
}

func (e *Extension) Pending(
	owner domain.ExtensionID,
	timeout time.Duration,
	onTimeout []byte,
	topic string,
) string {
	return e.continuations.Pending(owner, timeout, onTimeout, topic)
}

func (e *Extension) Complete(
	owner domain.ExtensionID,
	waitID string,
	value []byte,
) error {
	return e.continuations.Complete(owner, waitID, value)
}

func (e *Extension) Fail(
	owner domain.ExtensionID,
	waitID string,
	reason string,
) error {
	return e.continuations.Fail(owner, waitID, reason)
}

const crashAction = "crash"

func (e *Extension) Crash(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	_, err := e.standard(ctx, id, requestCrash)
	if !errors.Is(err, model.ErrFailed) {
		return err
	}
	e.containment.Restart(id)
	return nil
}

func requestCrash(
	_ context.Context,
) (
	results []any,
	err error,
) {
	return nil, &runtime.CrashError{Action: crashAction, Cause: fmt.Errorf("extension: %s requested", crashAction)}
}

func (e *Extension) RenameAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return e.registry.RenameAction(owner)
}

func (e *Extension) IconAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return e.registry.IconAction(owner)
}

func (e *Extension) RetryAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	return e.registry.RetryAction(owner)
}

func (e *Extension) HeldAction(
	owner domain.ExtensionID,
	action string,
) bool {
	return e.registry.HeldAction(owner, action)
}

func (e *Extension) SpaceOpened(
	spaceID string,
) {
	e.opened.Add(spaceID)
	e.timers.Open(spaceID)
}

func (e *Extension) SpaceClosed(
	ctx context.Context,
	spaceID string,
) error {
	e.opened.Remove(spaceID)
	e.timers.Close(spaceID)
	return e.decorations.CloseSpace(ctx, spaceID)
}

func (e *Extension) CallIn(
	ctx context.Context,
	spaceID string,
) (
	call contract.ContextCall,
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

func (e *Extension) Advance(
	space string,
) uint64 {
	revision, err := e.decorations.Advance(context.Background(), space)
	if err != nil {
		e.logger.Error("extension: advance slot revision", slog.String("space", space), slog.Any("error", err))
		return 0
	}
	return revision
}

func (e *Extension) CloseSpace(
	ctx context.Context,
	space string,
) error {
	return e.decorations.CloseSpace(ctx, space)
}

func (e *Extension) DeleteTarget(
	ctx context.Context,
	space string,
	kind string,
	id string,
) error {
	return e.decorations.DeleteTarget(ctx, space, decoration.Target{Kind: decoration.TargetKind(kind), ID: id})
}

func (e *Extension) Tools(
	id domain.ExtensionID,
) []registry.ToolDefinition {
	return e.registry.Tools(id)
}

func (e *Extension) Catalogue() registry.Catalogue {
	return e.registry.Catalogue()
}

func (e *Extension) Decorations(
	ctx context.Context,
	spaceID string,
) (
	snapshot decoration.Snapshot,
	err error,
) {
	return e.decorations.Snapshot(ctx, spaceID)
}

func (e *Extension) Constraints(
	ctx context.Context,
	owner domain.ExtensionID,
	folder string,
) (
	rules []constraint.Rule,
	err error,
) {
	return e.constraints.Constraints(ctx, owner.String(), folder)
}

func (e *Extension) Contributions() registry.Snapshot {
	return e.registry.Contributions()
}
