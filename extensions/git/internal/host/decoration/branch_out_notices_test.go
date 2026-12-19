package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestBranchOutNoticesSetThenGetRoundTripsTheNotice(t *testing.T) {
	cases := []struct {
		name   string
		notice notice.Notice
		want   view.Notice
	}{
		{
			"retryable failure",
			notice.Notice{Text: "Making a branch failed", Tone: notice.ToneNegative, Action: "git.branch-out-retry", TurnID: "turn-1", Params: []notice.Param{{Key: "branch", Value: "feat"}}},
			view.Notice{Text: "Making a branch failed", Tone: "negative", Action: pointerTo("git.branch-out-retry"), TurnID: pointerTo("turn-1"), Params: []pair.Pair{{Key: "branch", Value: "feat"}}},
		},
		{
			"plain",
			notice.Notice{Text: "Branch cancelled", Tone: notice.ToneNeutral},
			view.Notice{Text: "Branch cancelled", Tone: "neutral"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := fakedecoration.NewDecorations(fault.NewFaults())
			notices := decoration.NewBranchOutNotices(tableOf(source))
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
	notices := decoration.NewBranchOutNotices(tableOf(fakedecoration.NewDecorations(fault.NewFaults())))
	_, found, err := notices.Get("t1")
	requireEqual(t, err, nil)
	requireEqual(t, found, false)
}
