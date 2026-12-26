package fault

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

type Injector interface {
	Inject(ctx context.Context, fault condition.Fault) error
}
