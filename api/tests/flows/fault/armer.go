package fault

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

type Armer interface {
	Arm(ctx context.Context, fault condition.Fault) error
}
