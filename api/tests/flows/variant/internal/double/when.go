package double

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func RunWithoutShell(
	t *testing.T,
	step script.Step,
) error {
	t.Helper()
	r := NewRig()
	r.Shellless = true
	job := JobOf(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})
	return play.NewPlayer(engine.V1, r).Execute(context.Background(), job)
}
