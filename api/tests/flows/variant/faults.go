package variant

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Faults interface {
	Inject(ctx context.Context, fault scenario.Fault) error
}
