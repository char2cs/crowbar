package codex

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func playTool(
	ctx context.Context,
	t *turn,
	tool *script.Tool,
) error {
	id := cmp.Or(tool.ID, t.newID())
	if err := t.itemStarted(toolItem(tool, id, statusInProgress)); err != nil {
		return err
	}
	status, err := settle(ctx, t, tool, id)
	if err != nil || status == statusInProgress {
		return err
	}
	return t.itemCompleted(toolItem(tool, id, status))
}

func settle(
	ctx context.Context,
	t *turn,
	tool *script.Tool,
	id string,
) (
	status string,
	err error,
) {
	if tool.Ask != nil {
		declined, err := decide(ctx, t, approvalFor(tool, id))
		if err != nil || declined {
			return statusDeclined, err
		}
	}
	if err = streamOutput(ctx, t, tool, id); err != nil {
		return "", err
	}
	if err = t.pause(ctx, tool.MS); err != nil {
		return "", err
	}
	return settledStatus(tool.Status), nil
}

func approvalFor(
	tool *script.Tool,
	id string,
) approval {
	method := askCommand
	if tool.Kind == kindEdit {
		method = askFileChange
	}
	return approval{
		method:      method,
		itemID:      id,
		reason:      tool.Ask.Message,
		command:     tool.Target,
		suggestions: tool.Ask.Suggestions,
	}
}

func streamOutput(
	ctx context.Context,
	t *turn,
	tool *script.Tool,
	id string,
) error {
	if tool.OutputStream == "" {
		return nil
	}
	return streamText(ctx, t, notifyOutputDelta, id, speech{text: tool.OutputStream})
}
