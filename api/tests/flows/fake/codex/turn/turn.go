package turn

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

type Turn struct {
	Env    *Env
	Thread string
	ID     string
	Prompt string
	Cue    string
	Reply  string
}

func NewTurn(
	env *Env,
	thread string,
	id string,
	prompt string,
) *Turn {
	return &Turn{Env: env, Thread: thread, ID: id, Prompt: prompt, Cue: prompt}
}

func (t *Turn) Child(
	thread string,
	id string,
) *Turn {
	return &Turn{Env: t.Env, Thread: thread, ID: id, Cue: t.Cue}
}

func (t *Turn) NewID() string {
	return t.Env.Ids()
}

func (t *Turn) Pause(
	ctx context.Context,
	ms int,
) error {
	if ms <= 0 {
		return nil
	}
	return t.Env.Pace(ctx, ms)
}

func (t *Turn) Scoped(
	params map[string]any,
) map[string]any {
	params["threadId"] = t.Thread
	params["turnId"] = t.ID
	return params
}

func (t *Turn) Send(
	method string,
	params map[string]any,
) error {
	return t.Env.Wire.Notify(method, t.Scoped(params))
}

func (t *Turn) sendThread(
	method string,
	params map[string]any,
) error {
	params["threadId"] = t.Thread
	return t.Env.Wire.Notify(method, params)
}

func (t *Turn) ItemStarted(
	item map[string]any,
) error {
	return t.Send(wire.NotifyItemStarted, map[string]any{"item": item})
}

func (t *Turn) ItemCompleted(
	item map[string]any,
) error {
	return t.Send(wire.NotifyItemCompleted, map[string]any{"item": item})
}

func (t *Turn) Open() error {
	started := map[string]any{"id": t.ID, "status": wire.StatusInProgress, "items": []any{}}
	return t.sendThread(wire.NotifyTurnStarted, map[string]any{"turn": started})
}

func (t *Turn) Begin() error {
	if err := t.Open(); err != nil {
		return err
	}
	if t.Prompt == "" {
		return nil
	}
	item := map[string]any{
		"type":    wire.ItemUserMessage,
		"id":      t.NewID(),
		"content": []any{map[string]any{"type": wire.ContentText, "text": t.Prompt}},
	}
	if err := t.ItemStarted(item); err != nil {
		return err
	}
	return t.ItemCompleted(item)
}

func (t *Turn) Finish(
	end End,
) error {
	if end.Status == wire.StatusCompleted {
		if err := t.Env.Sessions.Remember(t.Thread); err != nil {
			return err
		}
	}
	idle := map[string]any{"status": map[string]any{"type": wire.StatusIdle}}
	if err := t.sendThread(wire.NotifyThreadStatus, idle); err != nil {
		return err
	}
	return t.sendThread(wire.NotifyTurnCompleted, map[string]any{"turn": t.completion(end)})
}

func (t *Turn) completion(
	end End,
) (
	completed map[string]any,
) {
	completed = map[string]any{"id": t.ID, "status": end.Status, "items": t.closingItems(end), "error": nil}
	if end.Status == wire.StatusFailed {
		completed["error"] = end.failure()
	}
	return completed
}

func (t *Turn) closingItems(
	end End,
) []any {
	text := t.Reply
	if end.Message != nil {
		text = *end.Message
	}
	if end.Status != wire.StatusCompleted || text == "" {
		return []any{}
	}
	return []any{agentMessage(t.NewID(), text, wire.PhaseFinalAnswer)}
}
