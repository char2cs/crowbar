package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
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
			notices := decoration.NewBranchOutNotices(tableOf(source))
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
	notices := decoration.NewBranchOutNotices(tableOf(fake.NewDecorations(fake.NewFaults())))
	_, found, err := notices.Get("t1")
	requireEqual(t, err, nil)
	requireEqual(t, found, false)
}
