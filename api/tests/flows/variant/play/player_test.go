package play_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestPlayerRunsWhenThenAndClosesTheSession(t *testing.T) {
	r := double.NewRig()
	job := double.JobOf(condition.VariantSteady, []script.Step{double.Post("thread.create"), {WaitFor: &invoke.WaitFor{Event: "turn.finished", Deadline: time.Second}}}, []script.Check{{Stream: "turn.finished"}})
	require.NoError(t, play.NewPlayer(engine.V1, r).Execute(context.Background(), job))
	require.Equal(t, []string{
		"open", "resolve:thread.create", "do:/thread.create", "read:turn.finished", "read:turn.finished", "close",
	}, r.Ops())
}

func TestPlayerFailureKeepsArtifactsAndStillCloses(t *testing.T) {
	r := double.NewRig()
	r.FailOn["do:/thread.create"] = double.ErrBoom
	err := play.NewPlayer(engine.V1, r).Execute(context.Background(), double.JobOf(condition.VariantSteady, []script.Step{double.Post("thread.create")}, []script.Check{{Stream: "x"}}))
	require.ErrorIs(t, err, double.ErrBoom)
	require.Equal(t, []string{"open", "resolve:thread.create", "do:/thread.create", "keep", "close"}, r.Ops())
}

func TestPlayerReportsCloseFailureOfAPassingRun(t *testing.T) {
	r := double.NewRig()
	r.FailOn["close"] = double.ErrBoom
	err := play.NewPlayer(engine.V1, r).Execute(context.Background(), double.JobOf(condition.VariantSteady, []script.Step{double.Post("a")}, []script.Check{{Stream: "x"}}))
	require.ErrorIs(t, err, double.ErrBoom)
}

func TestPlayerOpenFailure(t *testing.T) {
	r := double.NewRig()
	r.FailOn["open"] = double.ErrBoom
	err := play.NewPlayer(engine.V1, r).Execute(context.Background(), double.JobOf(condition.VariantSteady, []script.Step{double.Post("a")}, nil))
	require.ErrorIs(t, err, double.ErrBoom)
	require.Equal(t, []string{"open"}, r.Ops())
}

func TestPlayerSkipsExtensionVariantsOnTheBaseline(t *testing.T) {
	tests := []condition.Variant{
		condition.VariantExtOff,
		condition.VariantExtOnAfterOff,
		condition.VariantExtCrash,
		condition.VariantExtReinstall,
	}
	for _, name := range tests {
		t.Run(string(name), func(t *testing.T) {
			r := double.NewRig()
			err := play.NewPlayer(engine.V0, r).Execute(context.Background(), double.JobOf(name, []script.Step{double.Post("a")}, []script.Check{{Stream: "x"}}))
			require.ErrorIs(t, err, verdict.ErrSkipped)
			require.ErrorIs(t, err, play.ErrNeedsExtensions)
			require.Empty(t, r.Ops())
		})
	}
}

func TestPlayerRunsSteadyOnTheBaseline(t *testing.T) {
	r := double.NewRig()
	err := play.NewPlayer(engine.V0, r).Execute(context.Background(), double.JobOf(condition.VariantSteady, []script.Step{double.Post("a")}, []script.Check{{Stream: "x"}}))
	require.NoError(t, err)
}

func TestPlayerSettleFailureStopsBeforeThen(t *testing.T) {
	r := double.NewRig()
	r.FailOn["healthy"] = double.ErrBoom
	job := double.JobOf(condition.VariantExtCrash, []script.Step{double.Post("a")}, []script.Check{{Stream: "x"}})
	require.ErrorIs(t, play.NewPlayer(engine.V1, r).Execute(context.Background(), job), double.ErrBoom)
	require.NotContains(t, r.Ops(), "read:x")
}

func TestPlayerAppliesThePerVariantExpectation(t *testing.T) {
	expect := map[string]any{"status": 409, "variants": map[string]any{"engine-kill9-prompt": map[string]any{"status": 200}}}
	steps := []script.Step{{ID: "prompt", Post: &invoke.Call{Action: "a", Expect: expect}}}
	tests := []struct {
		name    string
		variant condition.Variant
		wantErr error
	}{
		{name: "the override matches the answer", variant: "engine-kill9-prompt"},
		{name: "another variant keeps the base status", variant: condition.VariantSteady, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			job := double.JobOf(tc.variant, steps, []script.Check{{Stream: "x"}})
			err := play.NewPlayer(engine.V1, double.NewRig()).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestPlayerAppliesThePerVersionExpectation(t *testing.T) {
	steps := []script.Step{{
		ID:   "create",
		Post: &invoke.Call{Action: "a", Expect: map[string]any{"status": 200}},
		Versions: map[engine.APIVersion]script.StepVersion{
			engine.V0: {Expect: map[string]any{"status": 201}},
		},
	}}
	tests := []struct {
		name    string
		version engine.APIVersion
		wantErr error
	}{
		{name: "v0 expects the override status", version: engine.V0, wantErr: ledger.ErrUnexpected},
		{name: "v1 keeps the base status", version: engine.V1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			job := double.JobOf(condition.VariantSteady, steps, []script.Check{{Stream: "x"}})
			err := play.NewPlayer(tc.version, double.NewRig()).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
