package alert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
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
			fake.Notice{Text: "Making a branch failed", Tone: "negative", Action: rootfix.PointerTo("git.branch-out-retry"), TurnID: rootfix.PointerTo("turn-1"), Params: []fake.Pair{{Key: "branch", Value: "feat"}}},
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
			notices := alert.NewBranchOutNotices(rootfix.TableOf(source))
			rootfix.RequireEqual(t, notices.Set("t1", tc.notice), nil)
			stored := source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices")
			rootfix.RequireEqual(t, len(stored), 1)
			rootfix.RequireEqual(t, *stored[0].Notice, tc.want)
			got, found, err := notices.Get("t1")
			rootfix.RequireEqual(t, err, nil)
			rootfix.RequireEqual(t, found, true)
			rootfix.RequireEqual(t, got.Text, tc.notice.Text)
			rootfix.RequireEqual(t, got.Tone, tc.notice.Tone)
			rootfix.RequireEqual(t, got.Action, tc.notice.Action)
			rootfix.RequireEqual(t, got.TurnID, tc.notice.TurnID)
			rootfix.RequireEqual(t, len(got.Params), len(tc.notice.Params))
		})
	}
}

func TestBranchOutNoticesGetReportsNotFoundBeforeAnyPush(t *testing.T) {
	notices := alert.NewBranchOutNotices(rootfix.TableOf(fake.NewDecorations(fake.NewFaults())))
	_, found, err := notices.Get("t1")
	rootfix.RequireEqual(t, err, nil)
	rootfix.RequireEqual(t, found, false)
}
