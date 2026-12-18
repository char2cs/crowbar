package extension

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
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
	call CallContext,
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
	call CallContext,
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
	calls []CallContext,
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
	call CallContext,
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
	call CallContext,
) error {
	return e.deliver(ctx, id, host.CallRoute(pool.Background), eventID, name, payload, call)
}

func (e *Extension) Signal(
	ctx context.Context,
	id domain.ExtensionID,
	name string,
	target string,
	payload string,
	call CallContext,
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
	call CallContext,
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
