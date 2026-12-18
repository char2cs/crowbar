package turn

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
)

func (t *Turn) askStep(
	ctx context.Context,
	action *inquiry.Ask,
) error {
	return t.ask(ctx, *action)
}

func (t *Turn) ask(
	ctx context.Context,
	prompt inquiry.Ask,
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

func (t *Turn) askOnce(
	ctx context.Context,
	prompt inquiry.Ask,
) error {
	if len(prompt.Questions) > 0 {
		return t.Conn.Request(ctx, rpc.MethodClarify, func(id string) any {
			return map[string]any{"request_id": id, "questions": prompt.Questions}
		})
	}
	return t.Conn.Request(ctx, rpc.MethodApproval, func(id string) any {
		return map[string]any{
			"request_id":  id,
			"description": prompt.Message,
			"tool_name":   prompt.ToolName,
			"command":     prompt.ToolTarget,
			"choices":     prompt.Suggestions,
		}
	})
}

func (t *Turn) elicit(
	ctx context.Context,
	action *inquiry.Elicit,
) error {
	return t.Conn.Request(ctx, cmp.Or(action.Mode, rpc.MethodSecret), func(id string) any {
		return map[string]any{"request_id": id, "prompt": action.Message}
	})
}
