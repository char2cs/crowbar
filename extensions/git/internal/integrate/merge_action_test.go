package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type mergeActionCase struct {
	name     string
	call     guest.Call
	values   string
	conflict bool
	reply    string
	kind     guest.ErrorKind
	strategy merge.Strategy
}

func (tc mergeActionCase) run(t *testing.T) {
	w := newWorld()
	w.outcome.ConflictsPending = tc.conflict
	result, err := invoke(t, w, "git.merge", tc.call, tc.values)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Value != tc.reply {
		t.Fatalf("reply = %q, want %q", result.Value, tc.reply)
	}
	if len(w.merges) != 1 || w.merges[0].Strategy != tc.strategy {
		t.Fatalf("merges = %+v, want one with strategy %q", w.merges, tc.strategy)
	}
}

func TestMergeAction(t *testing.T) {
	cases := []mergeActionCase{
		{
			name:     "the stored strategy when the page sends none",
			call:     guest.Call{FolderKey: cKey},
			values:   `{"workspace":"f1"}`,
			reply:    `{"conflictsPending":false}`,
			strategy: merge.StrategySquash,
		},
		{
			name:     "a chosen strategy and its conflicts",
			call:     guest.Call{FolderKey: cKey, OwnedFolder: cKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			reply:    `{"conflictsPending":true}`,
			strategy: merge.StrategyRebase,
		},
		{name: "a row with no parent", call: guest.Call{FolderKey: repoKey}, values: `{"workspace":"f1"}`, kind: guest.KindRefused},
		{name: "malformed values", call: guest.Call{FolderKey: cKey}, values: `{`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
