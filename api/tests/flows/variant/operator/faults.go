package operator

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

type Faults interface {
	Inject(ctx context.Context, fault condition.Fault) error
}
