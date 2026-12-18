package play

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

func PlayTool(
	ctx context.Context,
	t *turn.Turn,
	tool *toolcall.Tool,
) error {
	id := cmp.Or(tool.ID, t.NewID())
	if err := t.ItemStarted(turn.ToolItem(tool, id, wire.StatusInProgress)); err != nil {
		return err
	}
	status, err := settle(ctx, t, tool, id)
	if err != nil || status == wire.StatusInProgress {
		return err
	}
	return t.ItemCompleted(turn.ToolItem(tool, id, status))
}

func settle(
	ctx context.Context,
	t *turn.Turn,
	tool *toolcall.Tool,
	id string,
) (
	status string,
	err error,
) {
	if tool.Ask != nil {
		declined, err := turn.Decide(ctx, t, approvalFor(tool, id))
		if err != nil || declined {
			return wire.StatusDeclined, err
		}
	}
	if err = streamOutput(ctx, t, tool, id); err != nil {
		return "", err
	}
	if err = t.Pause(ctx, tool.MS); err != nil {
		return "", err
	}
	return turn.SettledStatus(tool.Status), nil
}

func approvalFor(
	tool *toolcall.Tool,
	id string,
) turn.Approval {
	method := wire.AskCommand
	if tool.Kind == wire.KindEdit {
		method = wire.AskFileChange
	}
	return turn.Approval{
		Method:      method,
		ItemID:      id,
		Reason:      tool.Ask.Message,
		Command:     tool.Target,
		Suggestions: tool.Ask.Suggestions,
	}
}

func streamOutput(
	ctx context.Context,
	t *turn.Turn,
	tool *toolcall.Tool,
	id string,
) error {
	if tool.OutputStream == "" {
		return nil
	}
	return turn.StreamText(ctx, t, wire.NotifyOutputDelta, id, turn.Speech{Text: tool.OutputStream})
}
