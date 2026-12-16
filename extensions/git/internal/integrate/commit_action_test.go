package integrate_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type commitActionCase struct {
	name   string
	key    string
	values string
	kind   guest.ErrorKind
	want   []merge.CommitRequest
}

func (tc commitActionCase) run(t *testing.T) {
	w := newWorld()
	result, err := invoke(t, w, "git.commit", guest.Call{FolderKey: tc.key}, tc.values)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !reflect.DeepEqual(w.commits, tc.want) {
		t.Fatalf("commits = %+v, want %+v", w.commits, tc.want)
	}
}

func TestCommitAction(t *testing.T) {
	cases := []commitActionCase{
		{
			name:   "commits the chosen paths with the message",
			key:    aKey,
			values: `{"workspace":"f1","message":"fix","paths":["a.ts"]}`,
			want:   []merge.CommitRequest{{Dir: "/w/a", Chosen: []string{"a.ts"}, Subject: "fix"}},
		},
		{name: "a locked branch", key: lockedKey, values: `{"message":"fix","paths":["a.ts"]}`, kind: guest.KindConflict},
		{name: "malformed values", key: aKey, values: `[`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
