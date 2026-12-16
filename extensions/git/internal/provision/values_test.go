package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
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

type codecCase struct {
	name string
	raw  string
	want provision.Values
	kind guest.ErrorKind
}

func (tc codecCase) run(t *testing.T) {
	got, err := provision.DecodeValues(tc.raw)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, got, tc.want)
}

func TestValuesCodec(t *testing.T) {
	cases := []codecCase{
		{name: "empty defaults to this worktree", want: provision.Values{Where: provision.WhereWorktree}},
		{
			name: "all fields",
			raw:  `{"where":"import","name":"n","remote":"origin/x","lock":true}`,
			want: provision.Values{Where: provision.WhereImport, Name: "n", Remote: "origin/x", Lock: true},
		},
		{name: "malformed", raw: `{"where":`, kind: guest.KindInvalid},
		{name: "wrong type", raw: `{"lock":"yes"}`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
