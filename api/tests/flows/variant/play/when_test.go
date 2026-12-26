package play_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestWhenStepsReachTheirSurface(t *testing.T) {
	advance := 5 * time.Second
	tests := []struct {
		name string
		step script.Step
		want string
	}{
		{name: "post", step: playbook.Post("space.create"), want: "do:/space.create"},
		{name: "get", step: script.Step{Get: &invoke.Call{Action: "space.list"}}, want: "do:/space.list"},
		{name: "cli", step: script.Step{CLI: &invoke.CLICall{Args: []string{"ext", "install"}}}, want: "cli:ext install"},
		{name: "wait-for", step: script.Step{WaitFor: &invoke.WaitFor{Event: "turn.finished", Deadline: time.Minute}}, want: "read:turn.finished"},
		{name: "clock.advance", step: script.Step{ClockAdvance: &advance}, want: "advance:5s"},
		{name: "fault", step: script.Step{Fault: &condition.Fault{Kind: condition.FaultRestart}}, want: "inject:restart:"},
		{name: "pane.eval", step: script.Step{PaneEval: &inspect.PaneEval{Label: "composer", Script: "focus()"}}, want: "eval:composer:focus()"},
		{name: "pane.query", step: script.Step{PaneQuery: &inspect.PaneQuery{Label: "chat", Expect: "hi"}}, want: "query:chat"},
		{name: "key", step: script.Step{Key: "mod+n"}, want: "key:mod+n"},
		{name: "type", step: script.Step{Type: "hello"}, want: "type:hello"},
		{name: "click", step: script.Step{Click: &gesture.Click{Target: "projects-retry", Button: "right", Count: 2}}, want: "click:projects-retry:right:2"},
		{name: "right-click", step: script.Step{RightClick: "row"}, want: "click:row:right:0"},
		{name: "drag", step: script.Step{Drag: &gesture.StepDrag{From: "row", To: "tab"}}, want: "drag:row:tab"},
		{name: "menu", step: script.Step{Menu: &gesture.StepMenu{Path: []string{"Crowbar", "Quit Crowbar"}}}, want: "menu:Crowbar>Quit Crowbar"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.PaneText = "hi there"
			job := playbook.Job(condition.VariantSteady, []script.Step{tc.step}, []script.Check{{Stream: "x"}})
			require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
			require.Contains(t, r.Ops(), tc.want)
		})
	}
}

func TestWhenShellStepsAreLeftOutOfAnAPIJob(t *testing.T) {
	r := fakerig.New()
	job := playbook.Job(condition.VariantSteady, []script.Step{{Key: "mod+n"}, playbook.Post("space.create")}, []script.Check{{Stream: "x"}})
	job.Case.Surface = kind.SurfaceAPI
	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
	require.Contains(t, r.Ops(), "do:/space.create")
	require.NotContains(t, r.Ops(), "key:mod+n")
}

func TestWhenStepFailuresNameTheStep(t *testing.T) {
	errBoom := errors.New("boom")
	r := fakerig.New()
	r.FailOn["key:b"] = errBoom
	job := playbook.Job(condition.VariantSteady, []script.Step{{Key: "a"}, {Key: "b"}, {Key: "c"}}, []script.Check{{Stream: "x"}})
	err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, errBoom)
	require.ErrorContains(t, err, "when step 2")
	require.NotContains(t, r.Ops(), "key:c")
}

func TestWhenWaitForPropagatesAMissedEvent(t *testing.T) {
	r := fakerig.New()
	r.FailOn["read:turn.finished"] = client.ErrEventNotSeen
	job := playbook.Job(condition.VariantSteady, []script.Step{{WaitFor: &invoke.WaitFor{Event: "turn.finished", Deadline: time.Second}}}, []script.Check{{Stream: "x"}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), client.ErrEventNotSeen)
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
			r := fakerig.New()
			r.Frames = map[string][]string{"row": slices.Clone(frames)}
			wait := &invoke.WaitFor{Event: "row", Deadline: time.Minute, Match: tc.match}
			job := playbook.Job(condition.VariantSteady, []script.Step{{WaitFor: wait}}, []script.Check{{Stream: "x"}})
			require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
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
		{name: "a duplicate", feed: []client.Frame{start, start, synced}, exactly: 1, wantErr: ledger.ErrUnexpected},
		{name: "none", feed: []client.Frame{other, synced}, exactly: 1, wantErr: ledger.ErrUnexpected},
		{name: "end never arrives", feed: []client.Frame{start}, exactly: 1, wantErr: client.ErrEventNotSeen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Feed = slices.Clone(tc.feed)
			wait := &invoke.WaitFor{
				Event: "row", Deadline: time.Minute, Exactly: tc.exactly,
				Match: map[string]any{"/kind": "start"}, Until: "synced", UntilMatch: map[string]any{"/scope": "a"},
			}
			job := playbook.Job(condition.VariantSteady, []script.Step{{WaitFor: wait}}, []script.Check{{Stream: "x"}})
			err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestWhenWaitForFailsWhenNoFrameMatches(t *testing.T) {
	r := fakerig.New()
	r.Frames = map[string][]string{"row": {`{"scope":{"id":"a"}}`}}
	wait := &invoke.WaitFor{Event: "row", Deadline: time.Minute, Match: map[string]any{"/scope/id": "z"}}
	job := playbook.Job(condition.VariantSteady, []script.Step{{WaitFor: wait}}, []script.Check{{Stream: "x"}})
	require.Error(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
}

func TestWhenWaitForExpandsMatchReferences(t *testing.T) {
	r := fakerig.New()
	r.Body = `{"data":{"id":"b"}}`
	r.Frames = map[string][]string{"row": {`{"scope":"a"}`, `{"scope":"b"}`}}
	wait := &invoke.WaitFor{Event: "row", Deadline: time.Minute, Match: map[string]any{"/scope": "${thread}"}}
	steps := []script.Step{
		{Get: &invoke.Call{Action: "thread.get"}, Capture: map[string]string{"thread": "/id"}},
		{WaitFor: wait},
	}
	job := playbook.Job(condition.VariantSteady, steps, []script.Check{{Stream: "x"}})
	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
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
		{name: "an unresolved reference", scope: "chat:${absent}", wantErr: ledger.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Body = `{"data":{"id":"b"}}`
			wait := &invoke.WaitFor{Event: "row", Scope: tc.scope, Deadline: time.Minute}
			steps := []script.Step{
				{Get: &invoke.Call{Action: "thread.get"}, Capture: map[string]string{"thread": "/id"}},
				{WaitFor: wait},
			}
			require.ErrorIs(t, fakerig.PlaySteps(r, steps), tc.wantErr)
			requireBeforeRead(t, r, tc.want)
		})
	}
}

func TestWhenCallsCarryExpandedHeaders(t *testing.T) {
	r := fakerig.New()
	r.Body = `{"data":{"id":"c1"}}`
	steps := []script.Step{
		{Get: &invoke.Call{Action: "thread.get"}, Capture: map[string]string{"thread": "/id"}},
		{Post: &invoke.Call{Action: "thread.delete", Headers: map[string]string{"Crowbar-Discard-Work": "${thread}"}}},
	}
	job := playbook.Job(condition.VariantSteady, steps, []script.Check{{Stream: "x"}})
	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
	require.Nil(t, r.Requests[0].Header)
	require.Equal(t, "c1", r.Requests[1].Header.Get("Crowbar-Discard-Work"))
}

func TestWhenCallFailuresAtEachLayer(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name   string
		failOn string
	}{
		{name: "resolving the action", failOn: "resolve:space.create"},
		{name: "sending the request", failOn: "do:/space.create"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.FailOn[tc.failOn] = errBoom
			job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("space.create")}, []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), errBoom)
		})
	}
}

func TestShellRestartWithoutAShellReportsErrNoShell(t *testing.T) {
	r := fakerig.New()
	r.Shellless = true
	job := playbook.Job(condition.VariantShellRestart, []script.Step{playbook.Post("a"), playbook.Post("b")}, []script.Check{{Stream: "x"}})
	require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), desk.ErrNoShell)
}

func readsOf(
	r *fakerig.Rig,
	event string,
) int {
	return len(slices.DeleteFunc(r.Ops(), func(op string) bool { return op != "read:"+event }))
}

func requireBeforeRead(
	t *testing.T,
	r *fakerig.Rig,
	op string,
) {
	t.Helper()
	if op == "" {
		return
	}
	ops := r.Ops()
	require.Less(t, slices.Index(ops, op), slices.Index(ops, "read:row"))
}

func TestWhenShellWaitHoldsUntilTheElementAppears(t *testing.T) {
	tests := []struct {
		name    string
		wait    gesture.ShellWait
		late    int
		wantErr error
	}{
		{name: "appears within the deadline", wait: gesture.ShellWait{ShellCheck: gesture.ShellCheck{ID: "tab-1", Deadline: time.Minute}}, late: 2},
		{name: "never appears", wait: gesture.ShellWait{ShellCheck: gesture.ShellCheck{ID: "tab-1", Deadline: time.Millisecond}}, late: 1 << 20, wantErr: ledger.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.Elements, r.Late = []observe.Element{{ID: "tab-1"}}, tc.late
			job := playbook.Job(condition.VariantSteady, []script.Step{{ShellWait: &tc.wait}}, []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestWhenAnExtOffFlowRunsTheOwnerStepsWrittenForExtOffAlone(t *testing.T) {
	tests := []struct {
		name    string
		onlyIn  []condition.Variant
		wantRun bool
	}{
		{name: "written for ext-off, where the flow says what the owner answers", onlyIn: []condition.Variant{condition.VariantExtOff}, wantRun: true},
		{name: "written for every variant"},
		{name: "written for more than ext-off", onlyIn: []condition.Variant{condition.VariantSteady, condition.VariantExtOff}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			step := playbook.Post("git.commit")
			step.OnlyIn = tc.onlyIn
			job := playbook.Job(condition.VariantExtOff, []script.Step{step}, []script.Check{{Stream: "x"}})
			err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
			require.Equal(t, tc.wantRun, err == nil, "%v", err)
		})
	}
}
