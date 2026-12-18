package play

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

func PlaySubagent(
	ctx context.Context,
	t *turn.Turn,
	sub *sequence.Subagent,
) error {
	child := t.Child(cmp.Or(sub.ID, t.NewID()), t.NewID())
	if err := t.ItemStarted(subAgentItem(t.NewID(), child.Thread, sub.Title)); err != nil {
		return err
	}
	if err := child.Open(); err != nil {
		return err
	}
	end, err := turn.EndOf(ctx, child.Env.Play(ctx, child, sub.Steps))
	if err != nil {
		return err
	}
	if sub.Status == wire.ScriptOpen {
		return nil
	}
	if sub.Result != "" {
		child.Reply = sub.Result
	}
	return child.Finish(childEnd(end, sub))
}

func childEnd(
	nested turn.TurnEnd,
	sub *sequence.Subagent,
) turn.TurnEnd {
	if nested.Status != wire.StatusCompleted || sub.Status == "" {
		return nested
	}
	switch sub.Status {
	case wire.StatusFailed:
		return turn.TurnEnd{Status: wire.StatusFailed, Reason: cmp.Or(sub.Result, wire.ChildFailure)}
	case wire.StatusInterrupted:
		return turn.TurnEnd{Status: wire.StatusInterrupted}
	}
	return nested
}

func subAgentItem(
	id string,
	thread string,
	title string,
) map[string]any {
	path := wire.SubAgentRoot
	if title != "" {
		path += "/" + title
	}
	return map[string]any{
		"type":            wire.ItemSubAgent,
		"id":              id,
		"kind":            wire.SubAgentStarted,
		"agentThreadId":   thread,
		"agentPath":       path,
		"model":           nil,
		"reasoningEffort": nil,
	}
}
