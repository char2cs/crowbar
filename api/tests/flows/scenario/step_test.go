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
		{name: "click", step: scenario.Step{Click: &scenario.Click{Target: "projects-retry"}}, declared: all},
		{name: "click without a target", step: scenario.Step{Click: &scenario.Click{}}, declared: all, wantErr: scenario.ErrMissingField},
		{name: "right-click", step: scenario.Step{RightClick: "row"}, declared: all},
		{name: "drag", step: scenario.Step{Drag: &scenario.StepDrag{From: "row", To: "tab"}}, declared: all},
		{name: "drag without an end", step: scenario.Step{Drag: &scenario.StepDrag{From: "row"}}, declared: all, wantErr: scenario.ErrMissingField},
		{name: "menu", step: scenario.Step{Menu: &scenario.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}}, declared: all},
		{name: "menu without a path", step: scenario.Step{Menu: &scenario.StepMenu{}}, declared: all, wantErr: scenario.ErrMissingField},
		{name: "menu with a blank entry", step: scenario.Step{Menu: &scenario.StepMenu{Path: []string{"Crowbar", ""}}}, declared: all, wantErr: scenario.ErrMissingField},
		{name: "paste", step: scenario.Step{Paste: &scenario.StepPaste{Text: "hi"}}, declared: all},
		{name: "paste without a source", step: scenario.Step{Paste: &scenario.StepPaste{}}, declared: all, wantErr: scenario.ErrPasteSource},
		{name: "post", step: scenario.Step{Post: &scenario.Call{Action: "thread.send"}}, declared: all},
		{name: "get", step: scenario.Step{Get: &scenario.Call{Action: "thread.get"}}, declared: all},
		{name: "get until", step: scenario.Step{GetUntil: &scenario.GetUntil{Call: scenario.Call{Action: "thread.get", Expect: map[string]any{"working": false}}, Deadline: time.Second}}, declared: all},
		{name: "get until without a deadline", step: scenario.Step{GetUntil: &scenario.GetUntil{Call: scenario.Call{Action: "thread.get", Expect: map[string]any{"working": false}}}}, declared: all, wantErr: scenario.ErrNoDeadline},
		{name: "cli", step: scenario.Step{CLI: &scenario.CLICall{Args: []string{"pair"}}}, declared: all},
		{name: "wait for", step: scenario.Step{WaitFor: &scenario.WaitFor{Event: "turn.finished", Deadline: time.Second}}, declared: apiOnly},
		{name: "clock advance", step: scenario.Step{ClockAdvance: &advance}, declared: apiOnly},
		{name: "fault", step: scenario.Step{Fault: &scenario.Fault{Kind: scenario.FaultKill9}}, declared: apiOnly},
		{name: "pane query", step: scenario.Step{PaneQuery: &scenario.PaneQuery{Label: "Chat"}}, declared: all},
		{name: "pane eval", step: scenario.Step{PaneEval: &scenario.PaneEval{Label: "Chat", Script: "1"}}, declared: all},
		{name: "pane check", step: scenario.Step{PaneCheck: &scenario.PaneCheck{Label: "Chat", Script: "1", Expect: map[string]any{"/a": 1}}}, declared: all},
		{name: "an api step in a cli flow", step: scenario.Step{Surface: scenario.SurfaceAPI, Post: &scenario.Call{Action: "space.create"}}, declared: []scenario.Surface{scenario.SurfaceCLI}},
		{name: "a surface that does not match the member", step: scenario.Step{Surface: scenario.SurfaceAPI, CLI: &scenario.CLICall{Args: []string{"pair"}}}, declared: all, wantErr: scenario.ErrSurfaceMismatch},
		{name: "an unknown surface", step: scenario.Step{Surface: "mobile", Post: &scenario.Call{Action: "a"}}, declared: all, wantErr: scenario.ErrUnknownSurface},
		{name: "a capture", step: scenario.Step{Post: &scenario.Call{Action: "a"}, Capture: map[string]string{"made": "/id"}}, declared: all},
		{name: "a capture without a pointer", step: scenario.Step{Post: &scenario.Call{Action: "a"}, Capture: map[string]string{"made": "id"}}, declared: all, wantErr: scenario.ErrBadPointer},
		{name: "a capture named after the workdir", step: scenario.Step{Post: &scenario.Call{Action: "a"}, Capture: map[string]string{"workdir": "/id"}}, declared: all, wantErr: scenario.ErrReservedCapture},
		{name: "a capture with a dotted name", step: scenario.Step{Post: &scenario.Call{Action: "a"}, Capture: map[string]string{"a.b": "/id"}}, declared: all, wantErr: scenario.ErrInvalidName},
		{name: "an id", step: scenario.Step{ID: "prompt", Post: &scenario.Call{Action: "a"}}, declared: all},
		{name: "a bad id", step: scenario.Step{ID: "a b", Post: &scenario.Call{Action: "a"}}, declared: all, wantErr: scenario.ErrInvalidName},
		{name: "an engine error fault", step: scenario.Step{Fault: &scenario.Fault{Kind: scenario.FaultEngineError, Op: "GET /x", Status: 500, Times: 1}}, declared: apiOnly},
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
