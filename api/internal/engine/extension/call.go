package extension

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	signalPayload   = "{}"
	maxWait         = time.Duration(math.MaxInt64)
	unexpectedTool  = "guest returned an unexpected tool outcome"
	decodeWaitError = "extension: decode awaited result: %w"
)

func (e *extension) Action(
	ctx context.Context,
	id domainextension.ID,
	action string,
	source origin.Origin,
	call scope.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.User), e.standard)
	if err != nil {
		return result, err
	}
	return exports.Actions.Action(ctx, action, e.contract.Scoping.Action(call, source), values)
}

func (e *extension) Prepare(
	ctx context.Context,
	id domainextension.ID,
	action string,
	source origin.Origin,
	call scope.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.User), e.standard)
	if err != nil {
		return result, err
	}
	return exports.Actions.Prepare(ctx, action, e.contract.Scoping.Action(call, source), values)
}

func (e *extension) Slot(
	ctx context.Context,
	id domainextension.ID,
	surface string,
	calls []scope.ContextCall,
) (
	items [][]wittypes.SlotItem,
	err error,
) {
	exports, err := e.exports(ctx, id, host.CallRoute(pool.Slot), e.pulled)
	if err != nil {
		return nil, err
	}
	builts := make([]model.Context, 0, len(calls))
	for _, call := range calls {
		built, slotErr := e.contract.Scoping.Slot(call)
		if slotErr != nil {
			return nil, slotErr
		}
		builts = append(builts, built)
	}
	return exports.Calls.Slot(ctx, surface, builts)
}

func (e *extension) Tool(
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
	exports, err := e.exports(ctx, id, host.CallRoute(pool.User), e.standard)
	if err != nil {
		return result, err
	}
	built, err := e.contract.Calling.Tool(call, provider)
	if err != nil {
		return result, err
	}
	outcome, err := exports.Calls.McpCall(ctx, name, args, built)
	if err != nil {
		return result, err
	}
	return e.settleTool(ctx, outcome)
}

func (e *extension) Event(
	ctx context.Context,
	id domainextension.ID,
	eventID string,
	name string,
	payload string,
	call scope.ContextCall,
) error {
	return e.deliver(ctx, id, host.CallRoute(pool.Background), eventID, name, payload, call)
}

func (e *extension) Signal(
	ctx context.Context,
	id domainextension.ID,
	name string,
	target string,
	payload string,
	call scope.ContextCall,
) error {
	return e.deliver(ctx, id, host.CoalesceRoute(target), "", name, payload, call)
}

func (e *extension) deliver(
	ctx context.Context,
	id domainextension.ID,
	delivery host.Route,
	eventID string,
	name string,
	payload string,
	call scope.ContextCall,
) error {
	exports, err := e.exports(ctx, id, delivery, e.standard)
	if err != nil {
		return err
	}
	built, err := e.contract.Scoping.Event(call, name)
	if err != nil {
		return err
	}
	return exports.Actions.OnEvent(ctx, eventID, name, payload, built)
}

func (e *extension) settleTool(
	ctx context.Context,
	outcome wittypes.ToolOutcome,
) (
	result wittypes.ToolResult,
	err error,
) {
	switch settled := outcome.(type) {
	case wittypes.ToolOutcomeDone:
		return settled.Value, nil
	case wittypes.ToolOutcomePending:
		return e.awaitTool(ctx, settled.Value)
	}
	return result, fault.Failed{Reason: unexpectedTool}
}

func (e *extension) awaitTool(
	ctx context.Context,
	waitID string,
) (
	result wittypes.ToolResult,
	err error,
) {
	encoded, err := e.continuations.Waiter.Await(ctx, waitID, maxWait)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(encoded, &result); err != nil {
		return result, fmt.Errorf(decodeWaitError, err)
	}
	return result, nil
}

func (e *extension) exports(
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
		return exporter.Exports{}, err
	}
	return e.contract.Calling.Exports(host.Instance{Id: id, Instances: started.Pool, Route: delivery, Run: run}), nil
}

func (e *extension) Pending(
	owner domainextension.ID,
	timeout time.Duration,
	onTimeout []byte,
	topic string,
) string {
	return e.continuations.Waiter.Pending(owner, timeout, onTimeout, topic)
}

func (e *extension) Complete(
	owner domainextension.ID,
	waitID string,
	value []byte,
) error {
	return e.continuations.Settler.Complete(owner, waitID, value)
}

func (e *extension) Fail(
	owner domainextension.ID,
	waitID string,
	reason string,
) error {
	return e.continuations.Settler.Fail(owner, waitID, reason)
}

const crashAction = "crash"

func (e *extension) Crash(
	ctx context.Context,
	id domainextension.ID,
) error {
	_, err := e.standard(ctx, id, requestCrash)
	if !errors.Is(err, fault.ErrFailed) {
		return err
	}
	e.containment.Runner.Restart(id)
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

func (e *extension) RenameAction(
	owner domainextension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.RenameAction(owner)
}

func (e *extension) RetryAction(
	owner domainextension.ID,
) (
	action string,
	declared bool,
) {
	return e.registry.RetryAction(owner)
}

func (e *extension) HeldAction(
	owner domainextension.ID,
	action string,
) bool {
	return e.registry.HeldAction(owner, action)
}

func (e *extension) SpaceOpened(
	spaceID string,
) {
	e.opened.Add(spaceID)
	e.timers.Spaces.Open(spaceID)
}

func (e *extension) SpaceClosed(
	ctx context.Context,
	spaceID string,
) error {
	e.opened.Remove(spaceID)
	e.timers.Spaces.Close(spaceID)
	return e.decorations.CloseSpace(ctx, spaceID)
}

func (e *extension) CallIn(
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

func (e *extension) Advance(
	space string,
) uint64 {
	revision, err := e.decorations.Advance(context.Background(), space)
	if err != nil {
		e.logger.Error("extension: advance slot revision", slog.String("space", space), slog.Any("error", err))
		return 0
	}
	return revision
}

func (e *extension) CloseSpace(
	ctx context.Context,
	space string,
) error {
	return e.decorations.CloseSpace(ctx, space)
}

func (e *extension) DeleteTarget(
	ctx context.Context,
	space string,
	kind string,
	id string,
) error {
	return e.decorations.DeleteTarget(ctx, space, subject.Target{Kind: subject.TargetKind(kind), ID: id})
}

func (e *extension) Tools(
	id domainextension.ID,
) []registry.ToolDefinition {
	return e.registry.Tools(id)
}

func (e *extension) Catalogue() registry.Catalogue {
	return e.registry.Catalogue()
}

func (e *extension) Decorations(
	ctx context.Context,
	spaceID string,
) (
	snapshot stored.Snapshot,
	err error,
) {
	return e.decorations.Snapshot(ctx, spaceID)
}

func (e *extension) Constraints(
	ctx context.Context,
	owner domainextension.ID,
	folder string,
) (
	rules []constraint.Rule,
	err error,
) {
	return e.constraints.Constraints(ctx, owner.String(), folder)
}

func (e *extension) Contributions() registry.Snapshot {
	return e.registry.Contributions()
}
