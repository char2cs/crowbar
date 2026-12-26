package cycle

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

const footerSlot = "new-thread.footer"

func gitCycle(
	ctx context.Context,
	flow harness.Flow,
) error {
	footer := map[string]any{"slot": footerSlot, "space": flow.Targets.RepoSpace, "folder": flow.Targets.GitFolder, "mode": "new"}
	decorations := map[string]any{"projectId": flow.Targets.RepoSpace}
	_, footerErr := flow.Caller.Call(ctx, "git.slot", footer)
	_, decorationsErr := flow.Caller.Call(ctx, "decoration.list", decorations)
	return errors.Join(wrapCycle("git", footerErr), wrapCycle("git", decorationsErr))
}
