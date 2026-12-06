package codex

import (
	"context"
)

type requestHandler func(
	ctx context.Context,
	c *connection,
	request frame,
) error

func requestHandlers() map[string]requestHandler {
	return map[string]requestHandler{
		methodInitialize:    initialize,
		methodThreadStart:   startThread,
		methodThreadResume:  resumeThread,
		methodTurnStart:     startTurn,
		methodTurnInterrupt: interruptTurn,
		methodCompactStart:  startCompaction,
	}
}

func refuseParams(
	c *connection,
	request frame,
	err error,
) error {
	return c.wire.refuse(request.ID, codeInvalidParams, err.Error())
}

func initialize(
	_ context.Context,
	c *connection,
	request frame,
) error {
	return c.wire.reply(request.ID, map[string]any{"userAgent": userAgent})
}

func startThread(
	_ context.Context,
	c *connection,
	request frame,
) error {
	var params struct {
		CWD string `json:"cwd"`
	}
	if err := request.decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	id := c.app.ids()
	if err := c.wire.reply(request.ID, map[string]any{"thread": map[string]any{"id": id}}); err != nil {
		return err
	}
	return c.wire.notify(notifyThreadStarted, map[string]any{"thread": map[string]any{"id": id, "cwd": params.CWD}})
}

func resumeThread(
	_ context.Context,
	c *connection,
	request frame,
) error {
	var params struct {
		ThreadID string `json:"threadId"`
	}
	if err := request.decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	if !c.app.sessions.Known(params.ThreadID) {
		return c.wire.refuse(request.ID, codeNoRollout, "no rollout found for thread id "+params.ThreadID)
	}
	return c.wire.reply(request.ID, map[string]any{"thread": map[string]any{"id": params.ThreadID}})
}

func startTurn(
	ctx context.Context,
	c *connection,
	request frame,
) error {
	var params struct {
		ThreadID string     `json:"threadId"`
		Input    []textPart `json:"input"`
	}
	if err := request.decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	started := newTurn(c, params.ThreadID, c.app.ids(), promptOf(params.Input))
	reply := map[string]any{"turn": map[string]any{"id": started.id, "status": statusInProgress, "items": []any{}}}
	if err := c.wire.reply(request.ID, reply); err != nil {
		return err
	}
	c.launch(ctx, started, c.app.plan.Steps)
	return nil
}

func interruptTurn(
	_ context.Context,
	c *connection,
	request frame,
) error {
	var params struct {
		TurnID string `json:"turnId"`
	}
	if err := request.decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	c.turns.interrupt(params.TurnID)
	return c.wire.reply(request.ID, map[string]any{})
}

func startCompaction(
	ctx context.Context,
	c *connection,
	request frame,
) error {
	var params struct {
		ThreadID string `json:"threadId"`
	}
	if err := request.decode(&params); err != nil {
		return refuseParams(c, request, err)
	}
	if err := c.wire.reply(request.ID, map[string]any{}); err != nil {
		return err
	}
	wrapper := newTurn(c, params.ThreadID, c.app.ids(), "")
	c.launch(ctx, wrapper, compactionSteps())
	return nil
}
