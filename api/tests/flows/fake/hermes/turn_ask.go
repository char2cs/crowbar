package hermesfake

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func (t *turn) askStep(
	ctx context.Context,
	action *script.Ask,
) error {
	return t.ask(ctx, *action)
}

func (t *turn) ask(
	ctx context.Context,
	prompt script.Ask,
) (
	first error,
) {
	count := max(prompt.Parallel, 1)
	answers := make(chan error, count)
	for range count {
		go func() { answers <- t.askOnce(ctx, prompt) }()
	}
	for range count {
		if err := <-answers; first == nil {
			first = err
		}
	}
	return first
}

func (t *turn) askOnce(
	ctx context.Context,
	prompt script.Ask,
) error {
	if len(prompt.Questions) > 0 {
		return t.conn.request(ctx, methodClarify, func(id string) any {
			return map[string]any{"request_id": id, "questions": prompt.Questions}
		})
	}
	return t.conn.request(ctx, methodApproval, func(id string) any {
		return map[string]any{
			"request_id":  id,
			"description": prompt.Message,
			"tool_name":   prompt.ToolName,
			"command":     prompt.ToolTarget,
			"choices":     prompt.Suggestions,
		}
	})
}

func (t *turn) elicit(
	ctx context.Context,
	action *script.Elicit,
) error {
	return t.conn.request(ctx, cmp.Or(action.Mode, methodSecret), func(id string) any {
		return map[string]any{"request_id": id, "prompt": action.Message}
	})
}
