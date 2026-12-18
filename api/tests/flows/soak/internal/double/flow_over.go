package double

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func FlowOver(
	caller harness.Caller,
) harness.Flow {
	targets := harness.Targets{Space: "space-1", RepoSpace: "repo-1", GitFolder: "folder-1"}
	return harness.Flow{Caller: caller, Clock: TickingClock{}, Targets: targets, Reconnect: func(context.Context) error { return nil }}
}
