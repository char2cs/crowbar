package play

import (
	"cmp"
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

func PlayAsk(
	ctx context.Context,
	t *turn.Turn,
	ask *inquiry.Ask,
) error {
	count := max(ask.Parallel, 1)
	group, ctx := errgroup.WithContext(ctx)
	for index := range count {
		group.Go(func() error {
			return PlayTool(ctx, t, approvalTool(ask, index, count))
		})
	}
	return group.Wait()
}

func approvalTool(
	ask *inquiry.Ask,
	index int,
	count int,
) *toolcall.Tool {
	message := ask.Message
	if count > 1 {
		message = fmt.Sprintf("%s (%d)", message, index+1)
	}
	return &toolcall.Tool{
		Name:    ask.ToolName,
		Target:  ask.ToolTarget,
		Input:   ask.ToolInput,
		ToolMCP: toolcall.ToolMCP{MCPServer: ask.MCPServer},
		Ask:     &inquiry.Ask{Message: message, Suggestions: ask.Suggestions},
	}
}

func PlayElicit(
	ctx context.Context,
	t *turn.Turn,
	elicit *inquiry.Elicit,
) error {
	params := t.Scoped(map[string]any{
		"serverName":      elicit.MCPServer,
		"mode":            cmp.Or(elicit.Mode, wire.ElicitationForm),
		"message":         elicit.Message,
		"requestedSchema": elicit.Schema,
	})
	_, err := t.Env.Wire.Call(ctx, wire.AskElicitation, params)
	return err
}
