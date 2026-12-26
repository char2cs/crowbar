package codex

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/dispatch"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

type requestHandler func(
	ctx context.Context,
	c *connection,
	request wire.Frame,
) error

func requestHandlers() map[string]requestHandler {
	return map[string]requestHandler{
		wire.MethodInitialize:    initialize,
		wire.MethodThreadStart:   startThread,
		wire.MethodThreadResume:  resumeThread,
		wire.MethodTurnStart:     startTurn,
		wire.MethodTurnInterrupt: interruptTurn,
		wire.MethodCompactStart:  startCompaction,
	}
}

func refuseParams(
	c *connection,
	request wire.Frame,
	err error,
) error {
	return c.wire.Refuse(request.ID, wire.CodeInvalidParams, err.Error())
}

func initialize(
	_ context.Context,
	c *connection,
	request wire.Frame,
) error {
	return c.wire.Reply(request.ID, map[string]any{"userAgent": wire.UserAgent})
}

func startThread(
	_ context.Context,
	c *connection,
	request wire.Frame,
) error {
	var params struct {
		CWD string `json:"cwd"`
	}
	if err := request.Decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	id := c.app.ids()
	if err := c.wire.Reply(request.ID, map[string]any{"thread": map[string]any{"id": id}}); err != nil {
		return err
	}
	return c.wire.Notify(wire.NotifyThreadStarted, map[string]any{"thread": map[string]any{"id": id, "cwd": params.CWD}})
}

func resumeThread(
	_ context.Context,
	c *connection,
	request wire.Frame,
) error {
	var params struct {
		ThreadID string `json:"threadId"`
	}
	if err := request.Decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	if !c.app.sessions.Known(params.ThreadID) {
		return c.wire.Refuse(request.ID, wire.CodeNoRollout, "no rollout found for thread id "+params.ThreadID)
	}
	return c.wire.Reply(request.ID, map[string]any{"thread": map[string]any{"id": params.ThreadID}})
}

func startTurn(
	ctx context.Context,
	c *connection,
	request wire.Frame,
) error {
	var params struct {
		ThreadID string     `json:"threadId"`
		Input    []textPart `json:"input"`
	}
	if err := request.Decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	started := turn.NewTurn(c.env, params.ThreadID, c.app.ids(), promptOf(params.Input))
	reply := map[string]any{"turn": map[string]any{"id": started.ID, "status": wire.StatusInProgress, "items": []any{}}}
	if err := c.wire.Reply(request.ID, reply); err != nil {
		return err
	}
	c.launch(ctx, started, c.app.plan.Steps)
	return nil
}

func interruptTurn(
	_ context.Context,
	c *connection,
	request wire.Frame,
) error {
	var params struct {
		TurnID string `json:"turnId"`
	}
	if err := request.Decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	c.turns.Interrupt(params.TurnID)
	return c.wire.Reply(request.ID, map[string]any{})
}

func startCompaction(
	ctx context.Context,
	c *connection,
	request wire.Frame,
) error {
	var params struct {
		ThreadID string `json:"threadId"`
	}
	if err := request.Decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	if err := c.wire.Reply(request.ID, map[string]any{}); err != nil {
		return err
	}
	wrapper := turn.NewTurn(c.env, params.ThreadID, c.app.ids(), "")
	c.launch(ctx, wrapper, dispatch.CompactionSteps())
	return nil
}
