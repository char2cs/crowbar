package codex

import "context"

type turn struct {
	conn   *connection
	thread string
	id     string
	prompt string
	reply  string
}

func newTurn(
	conn *connection,
	thread string,
	id string,
	prompt string,
) *turn {
	return &turn{conn: conn, thread: thread, id: id, prompt: prompt}
}

func (t *turn) child(
	thread string,
	id string,
) *turn {
	return &turn{conn: t.conn, thread: thread, id: id}
}

func (t *turn) newID() string {
	return t.conn.app.ids()
}

func (t *turn) pause(
	ctx context.Context,
	ms int,
) error {
	if ms <= 0 {
		return nil
	}
	return t.conn.app.pace(ctx, ms)
}

func (t *turn) scoped(
	params map[string]any,
) map[string]any {
	params["threadId"] = t.thread
	params["turnId"] = t.id
	return params
}

func (t *turn) send(
	method string,
	params map[string]any,
) error {
	return t.conn.wire.notify(method, t.scoped(params))
}

func (t *turn) sendThread(
	method string,
	params map[string]any,
) error {
	params["threadId"] = t.thread
	return t.conn.wire.notify(method, params)
}

func (t *turn) itemStarted(
	item map[string]any,
) error {
	return t.send(notifyItemStarted, map[string]any{"item": item})
}

func (t *turn) itemCompleted(
	item map[string]any,
) error {
	return t.send(notifyItemCompleted, map[string]any{"item": item})
}

func (t *turn) open() error {
	started := map[string]any{"id": t.id, "status": statusInProgress, "items": []any{}}
	return t.sendThread(notifyTurnStarted, map[string]any{"turn": started})
}

func (t *turn) begin() error {
	if err := t.open(); err != nil {
		return err
	}
	if t.prompt == "" {
		return nil
	}
	item := map[string]any{
		"type":    itemUserMessage,
		"id":      t.newID(),
		"content": []any{map[string]any{"type": contentText, "text": t.prompt}},
	}
	if err := t.itemStarted(item); err != nil {
		return err
	}
	return t.itemCompleted(item)
}

func (t *turn) finish(
	end turnEnd,
) error {
	if end.Status == statusCompleted {
		if err := t.conn.app.sessions.Remember(t.thread); err != nil {
			return err
		}
	}
	idle := map[string]any{"status": map[string]any{"type": statusIdle}}
	if err := t.sendThread(notifyThreadStatus, idle); err != nil {
		return err
	}
	return t.sendThread(notifyTurnCompleted, map[string]any{"turn": t.completion(end)})
}

func (t *turn) completion(
	end turnEnd,
) (
	completed map[string]any,
) {
	completed = map[string]any{"id": t.id, "status": end.Status, "items": t.closingItems(end), "error": nil}
	if end.Status == statusFailed {
		completed["error"] = end.failure()
	}
	return completed
}

func (t *turn) closingItems(
	end turnEnd,
) []any {
	text := t.reply
	if end.Message != nil {
		text = *end.Message
	}
	if end.Status != statusCompleted || text == "" {
		return []any{}
	}
	return []any{agentMessage(t.newID(), text, phaseFinalAnswer)}
}
