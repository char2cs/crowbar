package scenario_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestStepValidate(t *testing.T) {
	all := []scenario.Surface{scenario.SurfaceAPI, scenario.SurfaceCLI, scenario.SurfaceShell, scenario.SurfacePane}
	apiOnly := []scenario.Surface{scenario.SurfaceAPI}
	advance := 5 * time.Second
	negative := -time.Second
	tests := []struct {
		name     string
		step     scenario.Step
		declared []scenario.Surface
		wantErr  error
	}{
		{name: "key", step: scenario.Step{Key: "mod+n"}, declared: all},
		{name: "type", step: scenario.Step{Type: "hello"}, declared: all},
		{name: "post", step: scenario.Step{Post: &scenario.Call{Action: "thread.send"}}, declared: all},
		{name: "get", step: scenario.Step{Get: &scenario.Call{Action: "thread.get"}}, declared: all},
		{name: "cli", step: scenario.Step{CLI: &scenario.CLICall{Args: []string{"pair"}}}, declared: all},
		{name: "wait for", step: scenario.Step{WaitFor: &scenario.WaitFor{Event: "turn.finished", Deadline: time.Second}}, declared: apiOnly},
		{name: "clock advance", step: scenario.Step{ClockAdvance: &advance}, declared: apiOnly},
		{name: "fault", step: scenario.Step{Fault: &scenario.Fault{Kind: scenario.FaultKill9}}, declared: apiOnly},
		{name: "pane query", step: scenario.Step{PaneQuery: &scenario.PaneQuery{Label: "Chat"}}, declared: all},
		{name: "pane eval", step: scenario.Step{PaneEval: &scenario.PaneEval{Label: "Chat", Script: "1"}}, declared: all},
		{name: "negative advance", step: scenario.Step{ClockAdvance: &negative}, declared: all, wantErr: scenario.ErrNonPositiveAdvance},
		{name: "key without shell", step: scenario.Step{Key: "enter"}, declared: apiOnly, wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "pane without pane", step: scenario.Step{PaneQuery: &scenario.PaneQuery{Label: "Chat"}}, declared: apiOnly, wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "wait without deadline", step: scenario.Step{WaitFor: &scenario.WaitFor{Event: "x"}}, declared: all, wantErr: scenario.ErrNoDeadline},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(tc.declared), tc.wantErr)
		})
	}
}
