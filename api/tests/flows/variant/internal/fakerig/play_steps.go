package fakerig

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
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
	return play.NewActor(daemon.V1, r).Execute(context.Background(), playbook.Job(condition.VariantSteady, steps, then))
}
