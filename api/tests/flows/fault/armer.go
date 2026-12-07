package fault

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Armer interface {
	Arm(ctx context.Context, fault scenario.Fault) error
}
