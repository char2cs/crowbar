package commit_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type commitActionCase struct {
	name   string
	key    string
	values string
	Kind   problem.ErrorKind
	want   []save.CommitRequest
}

func (tc commitActionCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	result, err := rootfix.Invoke(t, w, "git.commit", invocation.Call{FolderKey: tc.key}, tc.values)
	if tc.Kind != "" {
		rootfix.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !reflect.DeepEqual(w.Commits, tc.want) {
		t.Fatalf("commits = %+v, want %+v", w.Commits, tc.want)
	}
}

func TestCommitAction(t *testing.T) {
	cases := []commitActionCase{
		{
			name:   "commits the chosen paths with the message",
			key:    rootfix.AKey,
			values: `{"workspace":"f1","message":"fix","paths":["a.ts"]}`,
			want:   []save.CommitRequest{{Dir: "/w/a", Chosen: []string{"a.ts"}, Subject: "fix"}},
		},
		{name: "a locked branch", key: rootfix.LockedKey, values: `{"message":"fix","paths":["a.ts"]}`, Kind: problem.KindConflict},
		{name: "malformed values", key: rootfix.AKey, values: `[`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
