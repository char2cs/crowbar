package pr_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

func TestStatusIsNoneUnlessTheForgeNamesOneItKnows(t *testing.T) {
	cases := map[pr.Pull]pr.Answer{
		pr.PullOpen:   {Pull: &pr.PullRequest{Status: "open"}},
		pr.PullMerged: {Pull: &pr.PullRequest{Status: "merged"}},
		pr.PullClosed: {Pull: &pr.PullRequest{Status: "closed"}},
	}
	for want, answer := range cases {
		if got := answer.Status(); got != want {
			t.Fatalf("status = %q, want %q", got, want)
		}
	}
	for _, answer := range []pr.Answer{{}, {Pull: &pr.PullRequest{Status: "draft"}}} {
		if got := answer.Status(); got != pr.PullNone {
			t.Fatalf("%+v = %q, want none", answer, got)
		}
	}
}
