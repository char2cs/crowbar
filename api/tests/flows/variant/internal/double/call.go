package double

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func PlaySteps(
	r *Rig,
	steps []script.Step,
	then ...script.Check,
) error {
	if then == nil {
		then = []script.Check{{Stream: "x"}}
	}
	return play.NewPlayer(engine.V1, r).Execute(context.Background(), JobOf(condition.VariantSteady, steps, then))
}
