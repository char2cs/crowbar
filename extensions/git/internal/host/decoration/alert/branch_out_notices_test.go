package alert_test

import (
	"testing"

	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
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
			view.Notice{Text: "Making a branch failed", Tone: "negative", Action: rootfix.PointerTo("git.branch-out-retry"), TurnID: rootfix.PointerTo("turn-1"), Params: []pair.Pair{{Key: "branch", Value: "feat"}}},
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
			notices := alert.NewBranchOutNotices(rootfix.TableOf(source))
			rootfix.RequireEqual(t, notices.Set("t1", tc.notice), nil)
			stored := source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices")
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
	notices := alert.NewBranchOutNotices(rootfix.TableOf(decoration.NewDecorations(fault.NewFaults())))
	_, found, err := notices.Get("t1")
	rootfix.RequireEqual(t, err, nil)
	rootfix.RequireEqual(t, found, false)
}
