package operation_test

import (
	"reflect"
	"testing"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

func TestWorkReachesTheOperation(t *testing.T) {
	h := newHarness(t)
	started, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	percent := uint8(40)
	started.SaveState("{\"step\":1}")
	started.Progress(&percent, "Merging")
	started.Progress(nil, "Almost")
	recorded := h.host.Operations.Started()[0]
	state, saved := recorded.SavedState()
	if !saved || state != "{\"step\":1}" {
		t.Fatalf("state = %q, saved %v", state, saved)
	}
	want := []domainoperation.ProgressUpdate{{Percent: &percent, Text: "Merging"}, {Text: "Almost"}}
	if updates := recorded.Updates(); !reflect.DeepEqual(updates, want) {
		t.Fatalf("updates = %+v, want %+v", updates, want)
	}
}

func TestCancelledFollowsTheHost(t *testing.T) {
	h := newHarness(t)
	started, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	if started.IsCancelled() {
		t.Fatal("cancelled before the host asked")
	}
	h.host.Operations.Started()[0].Cancel()
	if !started.IsCancelled() {
		t.Fatal("host cancel not seen")
	}
}

type finishCase struct {
	name string
	want domainoperation.Outcome
}

func (c finishCase) run(t *testing.T) {
	h := newHarness(t)
	started, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	requireNoError(t, c.finish(started))
	got, finished := h.host.Operations.Started()[0].Result()
	if !finished || got != c.want {
		t.Fatalf("result = %+v finished %v, want %+v", got, finished, c.want)
	}
	requireKind(t, started.Succeed("again"), problem.KindInvalid)
	requireKind(t, started.Fail("again"), problem.KindInvalid)
	requireDrops(t, h, 1)
}

func (c finishCase) finish(started operation.Operation) error {
	if c.want.Succeeded {
		return started.Succeed(c.want.Text)
	}
	return started.Fail(c.want.Text)
}

func requireDrops(
	t *testing.T,
	h *harness,
	want int,
) {
	t.Helper()
	if got := h.drops[witoperations.Operation(1)]; got != want {
		t.Fatalf("drops = %d, want %d", got, want)
	}
}

func TestFinishRecordsTheOutcomeAndDropsOnce(t *testing.T) {
	cases := []finishCase{
		{name: "succeeded with a note", want: domainoperation.Outcome{Succeeded: true, Text: "merged"}},
		{name: "succeeded without a note", want: domainoperation.Outcome{Succeeded: true}},
		{name: "failed", want: domainoperation.Outcome{Text: "conflicts"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFinishDropsEvenWhenTheHostRefuses(t *testing.T) {
	h := newHarness(t)
	started, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	h.host.Faults.Inject(fault.CallOperationFinish, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, started.Succeed(""), problem.KindUnavailable)
	requireDrops(t, h, 1)
}

func TestFinishedOperationsIgnoreFurtherWork(t *testing.T) {
	h := newHarness(t)
	started, err := h.port.Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	recorded := h.host.Operations.Started()[0]
	recorded.Cancel()
	requireNoError(t, started.Succeed(""))
	started.SaveState("late")
	started.Progress(nil, "late")
	_, saved := recorded.SavedState()
	if saved || len(recorded.Updates()) != 0 {
		t.Fatal("work reached a finished operation")
	}
	if started.IsCancelled() {
		t.Fatal("finished operation reports a cancel")
	}
}
