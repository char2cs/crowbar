package handoffcorpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
)

func TestStaticRecords_HandBackOneRepo(t *testing.T) {
	got := handoffcorpus.RunHandoff(t, handoffcorpus.HandoffCase{}, echo)

	handoffcorpus.RequireHandoff(t, got, map[string]string{"k": "{}"}, tally.Counts{"repos": 1, "workspaces": 0, "chats": 0, "rows": 0})
}
