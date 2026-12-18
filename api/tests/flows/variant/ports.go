package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func reservePorts(
	ctx context.Context,
	scope *Scope,
	names []string,
) error {
	for _, name := range names {
		port, err := sandbox.FreePort(ctx)
		if err != nil {
			return fmt.Errorf("reserve port %q: %w", name, err)
		}
		scope.Set(scenario.PortReference(name), port)
	}
	return nil
}
