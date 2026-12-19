package alert_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
)

func TestBranchOutNoticesSetThenGetRoundTripsTheNotice(t *testing.T) {
	cases := []struct {
		name   string
		notice branchout.Notice
		want   fake.Notice
	}{
		{
			"retryable failure",
			branchout.Notice{Text: "Making a branch failed", Tone: branchout.ToneNegative, Action: "git.branch-out-retry", TurnID: "turn-1", Params: []branchout.Param{{Key: "branch", Value: "feat"}}},
			fake.Notice{Text: "Making a branch failed", Tone: "negative", Action: pointerTo("git.branch-out-retry"), TurnID: pointerTo("turn-1"), Params: []fake.Pair{{Key: "branch", Value: "feat"}}},
		},
		{
			"plain",
			branchout.Notice{Text: "Branch cancelled", Tone: branchout.ToneNeutral},
			fake.Notice{Text: "Branch cancelled", Tone: "neutral"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := fake.NewDecorations(fake.NewFaults())
			notices := alert.NewBranchOutNotices(decorationfake.TableOf(source))
			requireEqual(t, notices.Set("t1", tc.notice), nil)
			stored := source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices")
			requireEqual(t, len(stored), 1)
			requireEqual(t, *stored[0].Notice, tc.want)
			got, found, err := notices.Get("t1")
			requireEqual(t, err, nil)
			requireEqual(t, found, true)
			requireEqual(t, got.Text, tc.notice.Text)
			requireEqual(t, got.Tone, tc.notice.Tone)
			requireEqual(t, got.Action, tc.notice.Action)
			requireEqual(t, got.TurnID, tc.notice.TurnID)
			requireEqual(t, len(got.Params), len(tc.notice.Params))
		})
	}
}

func TestBranchOutNoticesGetReportsNotFoundBeforeAnyPush(t *testing.T) {
	notices := alert.NewBranchOutNotices(decorationfake.TableOf(fake.NewDecorations(fake.NewFaults())))
	_, found, err := notices.Get("t1")
	requireEqual(t, err, nil)
	requireEqual(t, found, false)
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func pointerTo[T any](value T) *T {
	return &value
}
