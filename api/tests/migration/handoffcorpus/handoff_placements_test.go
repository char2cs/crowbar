package handoffcorpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
)

func TestHandoffPlacements_HandBackTheCaseChats(t *testing.T) {
	got := handoffcorpus.RunHandoff(t, handoffcorpus.HandoffCase{Chats: []tree.Chat{{ID: "a"}, {ID: "b"}}}, echo)

	handoffcorpus.RequireHandoff(t, got, map[string]string{"k": "{}"}, tally.Counts{"repos": 1, "workspaces": 0, "chats": 2, "rows": 0})
}
