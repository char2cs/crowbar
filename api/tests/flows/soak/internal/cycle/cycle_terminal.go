package cycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func terminalCycle(
	ctx context.Context,
	flow harness.Flow,
) (
	err error,
) {
	space := map[string]any{"projectId": flow.Targets.Space}
	created, err := flow.Caller.Call(ctx, "home.terminal.create", space)
	if err != nil {
		return fmt.Errorf("terminal cycle: %w", err)
	}
	var session struct {
		ID string `json:"sessionId"`
	}
	if err = created.Data(&session); err != nil {
		return fmt.Errorf("terminal cycle: %w", err)
	}
	remove := map[string]any{"projectId": flow.Targets.Space, "sessionId": session.ID}
	_, listErr := flow.Caller.Call(ctx, "home.terminal.list", space)
	_, removeErr := flow.Caller.Call(context.WithoutCancel(ctx), "home.terminal.delete", remove)
	return errors.Join(wrapCycle("terminal", listErr), wrapCycle("terminal", removeErr))
}

func wrapCycle(
	name string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s cycle: %w", name, err)
}
