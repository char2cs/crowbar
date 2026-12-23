package script_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func TestStepValidate(t *testing.T) {
	all := []kind.Surface{kind.SurfaceAPI, kind.SurfaceCLI, kind.SurfaceShell, kind.SurfacePane}
	apiOnly := []kind.Surface{kind.SurfaceAPI}
	advance := 5 * time.Second
	negative := -time.Second
	tests := []struct {
		name     string
		step     script.Step
		declared []kind.Surface
		wantErr  error
	}{
		{name: "key", step: script.Step{Key: "mod+n"}, declared: all},
		{name: "type", step: script.Step{Type: "hello"}, declared: all},
		{name: "relaunch", step: script.Step{Relaunch: true}, declared: all},
		{name: "relaunch without the shell", step: script.Step{Relaunch: true}, declared: apiOnly, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "click", step: script.Step{Click: &gesture.Click{Target: "projects-retry"}}, declared: all},
		{name: "click without a target", step: script.Step{Click: &gesture.Click{}}, declared: all, wantErr: kind.ErrMissingField},
		{name: "right-click", step: script.Step{RightClick: "row"}, declared: all},
		{name: "drag", step: script.Step{Drag: &gesture.StepDrag{From: "row", To: "tab"}}, declared: all},
		{name: "drag without an end", step: script.Step{Drag: &gesture.StepDrag{From: "row"}}, declared: all, wantErr: kind.ErrMissingField},
		{name: "menu", step: script.Step{Menu: &gesture.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}}, declared: all},
		{name: "menu without a path", step: script.Step{Menu: &gesture.StepMenu{}}, declared: all, wantErr: kind.ErrMissingField},
		{name: "menu with a blank entry", step: script.Step{Menu: &gesture.StepMenu{Path: []string{"Crowbar", ""}}}, declared: all, wantErr: kind.ErrMissingField},
		{name: "paste", step: script.Step{Paste: &gesture.StepPaste{Text: "hi"}}, declared: all},
		{name: "paste without a source", step: script.Step{Paste: &gesture.StepPaste{}}, declared: all, wantErr: gesture.ErrPasteSource},
		{name: "post", step: script.Step{Post: &invoke.Call{Action: "thread.send"}}, declared: all},
		{name: "get", step: script.Step{Get: &invoke.Call{Action: "thread.get"}}, declared: all},
		{name: "get until", step: script.Step{GetUntil: &invoke.GetUntil{Call: invoke.Call{Action: "thread.get", Expect: map[string]any{"working": false}}, Deadline: time.Second}}, declared: all},
		{name: "get until without a deadline", step: script.Step{GetUntil: &invoke.GetUntil{Call: invoke.Call{Action: "thread.get", Expect: map[string]any{"working": false}}}}, declared: all, wantErr: invoke.ErrNoDeadline},
		{name: "cli", step: script.Step{CLI: &invoke.CLICall{Args: []string{"pair"}}}, declared: all},
		{name: "wait for", step: script.Step{WaitFor: &invoke.WaitFor{Event: "turn.finished", Deadline: time.Second}}, declared: apiOnly},
		{name: "clock advance", step: script.Step{ClockAdvance: &advance}, declared: apiOnly},
		{name: "fault", step: script.Step{Fault: &condition.Fault{Kind: condition.FaultKill9}}, declared: apiOnly},
		{name: "pane query", step: script.Step{PaneQuery: &inspect.PaneQuery{Label: "Chat"}}, declared: all},
		{name: "pane eval", step: script.Step{PaneEval: &inspect.PaneEval{Label: "Chat", Script: "1"}}, declared: all},
		{name: "pane check", step: script.Step{PaneCheck: &inspect.PaneCheck{Label: "Chat", Script: "1", Expect: map[string]any{"/a": 1}}}, declared: all},
		{name: "an api step in a cli flow", step: script.Step{Surface: kind.SurfaceAPI, Post: &invoke.Call{Action: "space.create"}}, declared: []kind.Surface{kind.SurfaceCLI}},
		{name: "a surface that does not match the member", step: script.Step{Surface: kind.SurfaceAPI, CLI: &invoke.CLICall{Args: []string{"pair"}}}, declared: all, wantErr: script.ErrSurfaceMismatch},
		{name: "an unknown surface", step: script.Step{Surface: "mobile", Post: &invoke.Call{Action: "a"}}, declared: all, wantErr: kind.ErrUnknownSurface},
		{name: "a capture", step: script.Step{Post: &invoke.Call{Action: "a"}, Capture: map[string]string{"made": "/id"}}, declared: all},
		{name: "a capture without a pointer", step: script.Step{Post: &invoke.Call{Action: "a"}, Capture: map[string]string{"made": "id"}}, declared: all, wantErr: kind.ErrBadPointer},
		{name: "a capture named after the workdir", step: script.Step{Post: &invoke.Call{Action: "a"}, Capture: map[string]string{"workdir": "/id"}}, declared: all, wantErr: script.ErrReservedCapture},
		{name: "a capture with a dotted name", step: script.Step{Post: &invoke.Call{Action: "a"}, Capture: map[string]string{"a.b": "/id"}}, declared: all, wantErr: kind.ErrInvalidName},
		{name: "an id", step: script.Step{ID: "prompt", Post: &invoke.Call{Action: "a"}}, declared: all},
		{name: "a bad id", step: script.Step{ID: "a b", Post: &invoke.Call{Action: "a"}}, declared: all, wantErr: kind.ErrInvalidName},
		{name: "an engine error fault", step: script.Step{Fault: &condition.Fault{Kind: condition.FaultEngineError, Op: "GET /x", Status: 500, Times: 1}}, declared: apiOnly},
		{name: "negative advance", step: script.Step{ClockAdvance: &negative}, declared: all, wantErr: script.ErrNonPositiveAdvance},
		{name: "key without shell", step: script.Step{Key: "enter"}, declared: apiOnly, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "pane without pane", step: script.Step{PaneQuery: &inspect.PaneQuery{Label: "Chat"}}, declared: apiOnly, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "wait without deadline", step: script.Step{WaitFor: &invoke.WaitFor{Event: "x"}}, declared: all, wantErr: invoke.ErrNoDeadline},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(tc.declared), tc.wantErr)
		})
	}
}
