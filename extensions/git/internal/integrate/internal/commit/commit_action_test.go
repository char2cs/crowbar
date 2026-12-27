package commit_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/integration"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type commitActionCase struct {
	name   string
	action string
	key    string
	values string
	Kind   problem.ErrorKind
	want   []save.CommitRequest
	staged []string
}

func (tc commitActionCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "", "diff", "--cached", "--no-renames", "--diff-filter=D", "--name-only", "-z")
	result, err := integration.Invoke(t, w, tc.action, invocation.Call{FolderKey: tc.key}, tc.values)
	if tc.Kind != "" {
		integration.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !reflect.DeepEqual(w.Commits(), tc.want) || !slices.Equal(w.Stages(), tc.staged) {
		t.Fatalf("commits = %+v, want %+v; stages = %q, want %q", w.Commits(), tc.want, w.Stages(), tc.staged)
	}
}

func TestCommitAction(t *testing.T) {
	cases := []commitActionCase{
		{
			name:   "commits the chosen paths with the message",
			action: "git.commit",
			key:    integration.AKey,
			values: `{"workspace":"f1","message":"fix","paths":["a.ts"]}`,
			want:   []save.CommitRequest{{Dir: "/w/a", Chosen: []string{"a.ts"}, Subject: "fix"}},
		},
		{
			name:   "stages one piece of the chosen paths",
			action: "git.stage",
			key:    integration.AKey,
			values: `{"paths":["a.ts","b.ts"]}`,
			staged: []string{"/w/a a.ts b.ts"},
		},
		{
			name:   "a commit on a locked branch",
			action: "git.commit",
			key:    integration.LockedKey,
			values: `{"message":"fix","paths":["a.ts"]}`,
			Kind:   problem.KindConflict,
		},
		{
			name:   "a piece for a locked branch",
			action: "git.stage",
			key:    integration.LockedKey,
			values: `{"paths":["a.ts"]}`,
			Kind:   problem.KindConflict,
		},
		{name: "malformed values", action: "git.commit", key: integration.AKey, values: `[`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
