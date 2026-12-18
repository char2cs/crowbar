package cycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

const turnText = "count to ten"

func threadCycle(
	ctx context.Context,
	flow harness.Flow,
) (
	err error,
) {
	id := uuid.NewString()
	thread := map[string]any{"projectId": flow.Targets.Space, "id": id}
	create := map[string]any{"projectId": flow.Targets.Space, "id": id, "provider": "claude"}
	if _, err = flow.Caller.Call(ctx, "home.thread.create", create); err != nil {
		return fmt.Errorf("thread cycle: %w", err)
	}
	defer func() { err = errors.Join(err, removeThread(context.WithoutCancel(ctx), flow, thread)) }()
	prompt := map[string]any{"projectId": flow.Targets.Space, "id": id, "text": turnText, "clientRequestId": uuid.NewString()}
	if _, err = flow.Caller.Call(ctx, "home.thread.prompt", prompt); err != nil {
		return fmt.Errorf("thread cycle: %w", err)
	}
	if err = harness.Until(ctx, flow, "home.thread.get", thread, finishedTurn); err != nil {
		return fmt.Errorf("thread cycle: %w", err)
	}
	return nil
}

func removeThread(
	ctx context.Context,
	flow harness.Flow,
	thread map[string]any,
) error {
	_, stopErr := flow.Caller.Call(ctx, "home.thread.stop", thread)
	_, deleteErr := flow.Caller.Call(ctx, "home.thread.delete", thread)
	return wrapCycle("thread", errors.Join(stopErr, deleteErr))
}

func finishedTurn(
	response client.Response,
) bool {
	var state struct {
		Working bool   `json:"working"`
		Title   string `json:"title"`
	}
	return response.Data(&state) == nil && !state.Working && state.Title == turnText
}
