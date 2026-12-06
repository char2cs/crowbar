package codex

import (
	"cmp"
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func playAsk(
	ctx context.Context,
	t *turn,
	ask *script.Ask,
) error {
	count := max(ask.Parallel, 1)
	group, ctx := errgroup.WithContext(ctx)
	for index := range count {
		group.Go(func() error {
			return playTool(ctx, t, approvalTool(ask, index, count))
		})
	}
	return group.Wait()
}

func approvalTool(
	ask *script.Ask,
	index int,
	count int,
) *script.Tool {
	message := ask.Message
	if count > 1 {
		message = fmt.Sprintf("%s (%d)", message, index+1)
	}
	return &script.Tool{
		Name:    ask.ToolName,
		Target:  ask.ToolTarget,
		Input:   ask.ToolInput,
		ToolMCP: script.ToolMCP{MCPServer: ask.MCPServer},
		Ask:     &script.Ask{Message: message, Suggestions: ask.Suggestions},
	}
}

func playElicit(
	ctx context.Context,
	t *turn,
	elicit *script.Elicit,
) error {
	params := t.scoped(map[string]any{
		"serverName":      elicit.MCPServer,
		"mode":            cmp.Or(elicit.Mode, elicitationForm),
		"message":         elicit.Message,
		"requestedSchema": elicit.Schema,
	})
	_, err := t.conn.wire.call(ctx, askElicitation, params)
	return err
}
