package codex

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func playSubagent(
	ctx context.Context,
	t *turn,
	sub *script.Subagent,
) error {
	child := t.child(cmp.Or(sub.ID, t.newID()), t.newID())
	if err := t.itemStarted(subAgentItem(t.newID(), child.thread, sub.Title)); err != nil {
		return err
	}
	if err := child.open(); err != nil {
		return err
	}
	end, err := endOf(ctx, playSteps(ctx, child, sub.Steps))
	if err != nil {
		return err
	}
	if sub.Status == scriptOpen {
		return nil
	}
	if sub.Result != "" {
		child.reply = sub.Result
	}
	return child.finish(childEnd(end, sub))
}

func childEnd(
	nested turnEnd,
	sub *script.Subagent,
) turnEnd {
	if nested.Status != statusCompleted || sub.Status == "" {
		return nested
	}
	switch sub.Status {
	case statusFailed:
		return turnEnd{Status: statusFailed, Reason: cmp.Or(sub.Result, childFailure)}
	case statusInterrupted:
		return turnEnd{Status: statusInterrupted}
	}
	return nested
}

func subAgentItem(
	id string,
	thread string,
	title string,
) map[string]any {
	path := subAgentRoot
	if title != "" {
		path += "/" + title
	}
	return map[string]any{
		"type":            itemSubAgent,
		"id":              id,
		"kind":            subAgentStarted,
		"agentThreadId":   thread,
		"agentPath":       path,
		"model":           nil,
		"reasoningEffort": nil,
	}
}
