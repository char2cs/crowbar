package diff_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type resolveCase struct {
	name    string
	refs    fixedRefs
	commit  string
	want    string
	wantErr bool
}

func (tc resolveCase) run(t *testing.T) {
	got, err := diff.Resolve(tc.refs, invocation.Call{}, tc.commit)
	if (err != nil) != tc.wantErr || got != tc.want {
		t.Fatalf("Resolve = %q, %v; want %q (error %v)", got, err, tc.want, tc.wantErr)
	}
}

func TestResolve(t *testing.T) {
	cases := []resolveCase{
		{name: "base without a commit", refs: fixedRefs{ref: "fork"}, want: "fork"},
		{name: "commit range", commit: "abc", want: "abc^..abc"},
		{name: "option as commit", commit: "-x", wantErr: true},
		{name: "base failure", refs: fixedRefs{err: errBase}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
