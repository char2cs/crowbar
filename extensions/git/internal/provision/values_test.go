package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type valuesCase struct {
	name     string
	raw      string
	wantKind guest.ErrorKind
}

func (tc valuesCase) run(t *testing.T) {
	r := newRig(t)
	result, err := r.service.NewThread(r.call(), tc.raw)
	if tc.wantKind != "" {
		requireKind(t, err, tc.wantKind)
		return
	}
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	requireEqual(t, folderOf(t, result), r.repoKey())
}

func TestValues(t *testing.T) {
	cases := []valuesCase{
		{name: "empty means this worktree", raw: ""},
		{name: "empty object means this worktree", raw: "{}"},
		{name: "explicit this worktree", raw: `{"where":"this-worktree"}`},
		{name: "malformed json", raw: `{"where":`, wantKind: guest.KindInvalid},
		{name: "unknown destination", raw: `{"where":"elsewhere"}`, wantKind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
