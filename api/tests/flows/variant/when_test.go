package variant_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestWhenStepsReachTheirSurface(t *testing.T) {
	advance := 5 * time.Second
	tests := []struct {
		name string
		step scenario.Step
		want string
	}{
		{name: "post", step: post("space.create"), want: "do:/space.create"},
		{name: "get", step: scenario.Step{Get: &scenario.Call{Action: "space.list"}}, want: "do:/space.list"},
		{name: "cli", step: scenario.Step{CLI: &scenario.CLICall{Args: []string{"ext", "install"}}}, want: "cli:ext install"},
		{name: "wait-for", step: scenario.Step{WaitFor: &scenario.WaitFor{Event: "turn.finished", Deadline: time.Minute}}, want: "read:turn.finished"},
		{name: "clock.advance", step: scenario.Step{ClockAdvance: &advance}, want: "advance:5s"},
		{name: "fault", step: scenario.Step{Fault: &scenario.Fault{Kind: scenario.FaultRestart}}, want: "inject:restart:"},
		{name: "pane.eval", step: scenario.Step{PaneEval: &scenario.PaneEval{Label: "composer", Script: "focus()"}}, want: "eval:composer:focus()"},
		{name: "pane.query", step: scenario.Step{PaneQuery: &scenario.PaneQuery{Label: "chat", Expect: "hi"}}, want: "query:chat"},
		{name: "key", step: scenario.Step{Key: "mod+n"}, want: "key:mod+n"},
		{name: "type", step: scenario.Step{Type: "hello"}, want: "type:hello"},
		{name: "click", step: scenario.Step{Click: &scenario.Click{Target: "projects-retry", Button: "right", Count: 2}}, want: "click:projects-retry:right:2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.paneText = "hi there"
			job := jobOf(scenario.VariantSteady, []scenario.Step{tc.step}, []scenario.Check{{Stream: "x"}})
			require.NoError(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
			require.Contains(t, r.ops(), tc.want)
		})
	}
}

func TestWhenShellStepsAreLeftOutOfAnAPIJob(t *testing.T) {
	r := newRig()
	job := jobOf(scenario.VariantSteady, []scenario.Step{{Key: "mod+n"}, post("space.create")}, []scenario.Check{{Stream: "x"}})
	job.Case.Surface = scenario.SurfaceAPI
	require.NoError(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
	require.Contains(t, r.ops(), "do:/space.create")
	require.NotContains(t, r.ops(), "key:mod+n")
}

func TestWhenStepFailuresNameTheStep(t *testing.T) {
	r := newRig()
	r.failOn["key:b"] = errBoom
	job := jobOf(scenario.VariantSteady, []scenario.Step{{Key: "a"}, {Key: "b"}, {Key: "c"}}, []scenario.Check{{Stream: "x"}})
	err := variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, errBoom)
	require.ErrorContains(t, err, "when step 2")
	require.NotContains(t, r.ops(), "key:c")
}

func TestWhenWaitForPropagatesAMissedEvent(t *testing.T) {
	r := newRig()
	r.failOn["read:turn.finished"] = client.ErrEventNotSeen
	job := jobOf(scenario.VariantSteady, []scenario.Step{{WaitFor: &scenario.WaitFor{Event: "turn.finished", Deadline: time.Second}}}, []scenario.Check{{Stream: "x"}})
	require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), client.ErrEventNotSeen)
}

func TestWhenCallFailuresAtEachLayer(t *testing.T) {
	tests := []struct {
		name   string
		failOn string
	}{
		{name: "resolving the action", failOn: "resolve:space.create"},
		{name: "sending the request", failOn: "do:/space.create"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.failOn[tc.failOn] = errBoom
			job := jobOf(scenario.VariantSteady, []scenario.Step{post("space.create")}, []scenario.Check{{Stream: "x"}})
			require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), errBoom)
		})
	}
}

func runWithoutShell(
	t *testing.T,
	step scenario.Step,
) error {
	t.Helper()
	r := newRig()
	r.shellless = true
	job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})
	return variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
}

func TestShellRestartWithoutAShellReportsErrNoShell(t *testing.T) {
	r := newRig()
	r.shellless = true
	job := jobOf(scenario.VariantShellRestart, []scenario.Step{post("a"), post("b")}, []scenario.Check{{Stream: "x"}})
	require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), variant.ErrNoShell)
}
