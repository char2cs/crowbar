package where_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type valuesCase struct {
	name     string
	raw      string
	wantKind problem.ErrorKind
}

func (tc valuesCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := newThread(r, r.Call(), tc.raw)
	if tc.wantKind != "" {
		provisionrig.RequireKind(t, err, tc.wantKind)
		return
	}
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), r.RepoKey())
}

func TestValues(t *testing.T) {
	cases := []valuesCase{
		{name: "empty means this worktree", raw: ""},
		{name: "empty object means this worktree", raw: "{}"},
		{name: "explicit this worktree", raw: `{"where":"this-worktree"}`},
		{name: "malformed json", raw: `{"where":`, wantKind: problem.KindInvalid},
		{name: "unknown destination", raw: `{"where":"elsewhere"}`, wantKind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type codecCase struct {
	name string
	raw  string
	want where.Values
	kind problem.ErrorKind
}

func (tc codecCase) run(t *testing.T) {
	got, err := where.DecodeValues(tc.raw)
	if tc.kind != "" {
		provisionrig.RequireKind(t, err, tc.kind)
		return
	}
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	assertion.RequireEqual(t, got, tc.want)
}

func TestValuesCodec(t *testing.T) {
	cases := []codecCase{
		{name: "empty defaults to this worktree", want: where.Values{Where: where.Worktree}},
		{
			name: "all fields",
			raw:  `{"where":"import","name":"n","remote":"origin/x","lock":true}`,
			want: where.Values{Where: where.Import, Name: "n", Remote: "origin/x", Lock: true},
		},
		{name: "malformed", raw: `{"where":`, kind: problem.KindInvalid},
		{name: "wrong type", raw: `{"lock":"yes"}`, kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
