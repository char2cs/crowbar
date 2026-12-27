package pr_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

func TestARecordSpeaksOnlyForTheBranchItWasTakenOf(t *testing.T) {
	record := pr.Record{Branch: "feat", Status: pr.PullMerged}
	if got := record.Of("feat"); got != pr.PullMerged {
		t.Fatalf("feat = %q", got)
	}
	if got := record.Of("renamed"); got != pr.PullNone {
		t.Fatalf("renamed = %q", got)
	}
}
