package alert_test

import (
	"reflect"
	"testing"

	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
)

func TestBranchOutNoticesSetThenGetRoundTripsTheNotice(t *testing.T) {
	cases := []struct {
		name   string
		notice domainnotice.Notice
		want   view.Notice
	}{
		{
			"retryable failure",
			domainnotice.Notice{Text: "Making a branch failed", Tone: domainnotice.ToneNegative, Action: "git.branch-out-retry", TurnID: "turn-1", Params: []domainnotice.Param{{Key: "branch", Value: "feat"}}},
			view.Notice{Text: "Making a branch failed", Tone: "negative", Action: pointerTo("git.branch-out-retry"), TurnID: pointerTo("turn-1"), Params: []pair.Pair{{Key: "branch", Value: "feat"}}},
		},
		{
			"plain",
			domainnotice.Notice{Text: "Branch cancelled", Tone: domainnotice.ToneNeutral},
			view.Notice{Text: "Branch cancelled", Tone: "neutral"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := decoration.NewDecorations(fault.NewFaults())
			notices := alert.NewBranchOutNotices(decorationfake.TableOf(source))
			requireEqual(t, notices.Set("t1", tc.notice), nil)
			stored := source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices")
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
	notices := alert.NewBranchOutNotices(decorationfake.TableOf(decoration.NewDecorations(fault.NewFaults())))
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
