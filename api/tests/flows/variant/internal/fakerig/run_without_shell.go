package fakerig

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func RunWithoutShell(
	step script.Step,
) error {
	r := New()
	r.Shellless = true
	job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})
	return play.NewActor(daemon.V1, r).Execute(context.Background(), job)
}
