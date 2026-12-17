package variant_test

import (
	"context"
	"slices"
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
		{name: "right-click", step: scenario.Step{RightClick: "row"}, want: "click:row:right:0"},
		{name: "drag", step: scenario.Step{Drag: &scenario.StepDrag{From: "row", To: "tab"}}, want: "drag:row:tab"},
		{name: "menu", step: scenario.Step{Menu: &scenario.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}}, want: "menu:Crowbar>Quit Crowbar"},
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

func TestWhenWaitForHoldsUntilTheFrameMatches(t *testing.T) {
	frames := []string{
		`{"t":"row","scope":{"id":"a"},"rows":[{"kind":"say"}]}`,
		`{"t":"row","scope":{"id":"b"},"rows":[{"kind":"say"}]}`,
		`{"t":"row","scope":{"id":"b"},"rows":[{"kind":"say"},{"kind":"ask"}]}`,
	}
	tests := []struct {
		name      string
		match     map[string]any
		wantReads int
	}{
		{name: "no predicate returns on the first frame", wantReads: 1},
		{name: "a keyed wait skips other scopes", match: map[string]any{"/scope/id": "b"}, wantReads: 2},
		{name: "a predicate over an array", match: map[string]any{"/scope/id": "b", "/rows[kind=ask]/kind": "ask"}, wantReads: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.frames = map[string][]string{"row": slices.Clone(frames)}
			wait := &scenario.WaitFor{Event: "row", Deadline: time.Minute, Match: tc.match}
			job := jobOf(scenario.VariantSteady, []scenario.Step{{WaitFor: wait}}, []scenario.Check{{Stream: "x"}})
			require.NoError(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
			require.Equal(t, tc.wantReads, readsOf(r, "row"))
		})
	}
}

func TestWhenWaitForExactlyCountsMatchingFramesUntilTheEndEvent(t *testing.T) {
	start := client.Frame{Event: "row", Raw: []byte(`{"scope":"a","kind":"start"}`)}
	other := client.Frame{Event: "row", Raw: []byte(`{"scope":"a","kind":"end"}`)}
	elsewhere := client.Frame{Event: "synced", Raw: []byte(`{"scope":"b"}`)}
	synced := client.Frame{Event: "synced", Raw: []byte(`{"scope":"a"}`)}
	tests := []struct {
		name    string
		feed    []client.Frame
		exactly int
		wantErr error
	}{
		{name: "one match", feed: []client.Frame{other, start, elsewhere, synced}, exactly: 1},
		{name: "default is one", feed: []client.Frame{start, synced}},
		{name: "two matches", feed: []client.Frame{start, start, synced}, exactly: 2},
		{name: "a duplicate", feed: []client.Frame{start, start, synced}, exactly: 1, wantErr: variant.ErrUnexpected},
		{name: "none", feed: []client.Frame{other, synced}, exactly: 1, wantErr: variant.ErrUnexpected},
		{name: "end never arrives", feed: []client.Frame{start}, exactly: 1, wantErr: client.ErrEventNotSeen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.feed = slices.Clone(tc.feed)
			wait := &scenario.WaitFor{
				Event: "row", Deadline: time.Minute, Exactly: tc.exactly,
				Match: map[string]any{"/kind": "start"}, Until: "synced", UntilMatch: map[string]any{"/scope": "a"},
			}
			job := jobOf(scenario.VariantSteady, []scenario.Step{{WaitFor: wait}}, []scenario.Check{{Stream: "x"}})
			err := variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestWhenWaitForFailsWhenNoFrameMatches(t *testing.T) {
	r := newRig()
	r.frames = map[string][]string{"row": {`{"scope":{"id":"a"}}`}}
	wait := &scenario.WaitFor{Event: "row", Deadline: time.Minute, Match: map[string]any{"/scope/id": "z"}}
	job := jobOf(scenario.VariantSteady, []scenario.Step{{WaitFor: wait}}, []scenario.Check{{Stream: "x"}})
	require.Error(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
}

func TestWhenWaitForExpandsMatchReferences(t *testing.T) {
	r := newRig()
	r.body = `{"data":{"id":"b"}}`
	r.frames = map[string][]string{"row": {`{"scope":"a"}`, `{"scope":"b"}`}}
	wait := &scenario.WaitFor{Event: "row", Deadline: time.Minute, Match: map[string]any{"/scope": "${thread}"}}
	steps := []scenario.Step{
		{Get: &scenario.Call{Action: "thread.get"}, Capture: map[string]string{"thread": "/id"}},
		{WaitFor: wait},
	}
	job := jobOf(scenario.VariantSteady, steps, []scenario.Check{{Stream: "x"}})
	require.NoError(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
	require.Equal(t, 2, readsOf(r, "row"))
}

func TestWhenWaitForSubscribesToItsScopeBeforeReading(t *testing.T) {
	tests := []struct {
		name    string
		scope   string
		want    string
		wantErr error
	}{
		{name: "no scope"},
		{name: "a chat scope by captured thread id", scope: "chat:${thread}", want: "subscribe:chat:b"},
		{name: "an unresolved reference", scope: "chat:${absent}", wantErr: variant.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.body = `{"data":{"id":"b"}}`
			wait := &scenario.WaitFor{Event: "row", Scope: tc.scope, Deadline: time.Minute}
			steps := []scenario.Step{
				{Get: &scenario.Call{Action: "thread.get"}, Capture: map[string]string{"thread": "/id"}},
				{WaitFor: wait},
			}
			require.ErrorIs(t, playSteps(r, steps), tc.wantErr)
			requireBeforeRead(t, r, tc.want)
		})
	}
}

func TestWhenCallsCarryExpandedHeaders(t *testing.T) {
	r := newRig()
	r.body = `{"data":{"id":"c1"}}`
	steps := []scenario.Step{
		{Get: &scenario.Call{Action: "thread.get"}, Capture: map[string]string{"thread": "/id"}},
		{Post: &scenario.Call{Action: "thread.delete", Headers: map[string]string{"Crowbar-Discard-Work": "${thread}"}}},
	}
	job := jobOf(scenario.VariantSteady, steps, []scenario.Check{{Stream: "x"}})
	require.NoError(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job))
	require.Nil(t, r.requests[0].Header)
	require.Equal(t, "c1", r.requests[1].Header.Get("Crowbar-Discard-Work"))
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

func readsOf(
	r *rig,
	event string,
) int {
	return len(slices.DeleteFunc(r.ops(), func(op string) bool { return op != "read:"+event }))
}

func requireBeforeRead(
	t *testing.T,
	r *rig,
	op string,
) {
	t.Helper()
	if op == "" {
		return
	}
	ops := r.ops()
	require.Less(t, slices.Index(ops, op), slices.Index(ops, "read:row"))
}

func TestWhenShellWaitHoldsUntilTheElementAppears(t *testing.T) {
	tests := []struct {
		name    string
		wait    scenario.ShellWait
		late    int
		wantErr error
	}{
		{name: "appears within the deadline", wait: scenario.ShellWait{ShellCheck: scenario.ShellCheck{ID: "tab-1", Deadline: time.Minute}}, late: 2},
		{name: "never appears", wait: scenario.ShellWait{ShellCheck: scenario.ShellCheck{ID: "tab-1", Deadline: time.Millisecond}}, late: 1 << 20, wantErr: variant.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.elements, r.late = []variant.Element{{ID: "tab-1"}}, tc.late
			job := jobOf(scenario.VariantSteady, []scenario.Step{{ShellWait: &tc.wait}}, []scenario.Check{{Stream: "x"}})
			require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}
