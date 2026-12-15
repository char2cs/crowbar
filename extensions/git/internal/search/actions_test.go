package search_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
)

var errBase = errors.New("no base")

type fixedRefs struct {
	ref string
	err error
}

func (f fixedRefs) Base(guest.Call) (
	ref string,
	err error,
) {
	return f.ref, f.err
}

type actionCase struct {
	name   string
	values string
	bare   bool
	refs   func(base string) fixedRefs
	want   string
	kind   guest.ErrorKind
}

func (tc actionCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("a.txt", "a\nAlpha beta\n")
	repo.Git("commit", "--quiet", "-am", "edit")
	repo.Write("a.txt", "a\nAlpha beta\nsecond needle\n")
	refs := fixedRefs{ref: base}
	if tc.refs != nil {
		refs = tc.refs(base)
	}
	call := guest.Call{CWD: repo.Dir()}
	if tc.bare {
		call.CWD = ""
	}
	result, err := search.New(search.NewExecGit(repo)).Actions(refs)[search.ActionSearch](call, tc.values)
	if tc.kind != "" {
		var failure guest.Error
		if !errors.As(err, &failure) || failure.Kind != tc.kind {
			t.Fatalf("error = %v, want kind %s", err, tc.kind)
		}
		return
	}
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if !strings.Contains(result.Value, tc.want) {
		t.Fatalf("value = %s, want it to contain %s", result.Value, tc.want)
	}
}

func TestSearchAction(t *testing.T) {
	cases := []actionCase{
		{
			name: "working tree", values: `{"workspace":"ws-1","query":"needle"}`,
			want: `"hits":[{"path":"a.txt","side":"new","lineNumber":3,"preview":"second needle"}`,
		},
		{
			name: "options", values: `{"workspace":"ws-1","query":"ALPHA","regex":true,"caseSensitive":true,"limit":20}`,
			want: `"truncated":false`,
		},
		{
			name: "commit", values: `{"workspace":"ws-1","commit":"HEAD","query":"Alpha"}`,
			want: `"preview":"Alpha beta"`,
		},
		{name: "empty query", values: `{"query":""}`, want: `"hits":null`},
		{name: "bad pattern", values: `{"query":"(","regex":true}`, kind: guest.KindInvalid},
		{name: "option as commit", values: `{"query":"x","commit":"--all"}`, kind: guest.KindInvalid},
		{
			name: "base unresolved", values: `{"query":"x"}`, kind: guest.KindFailed,
			refs: func(string) fixedRefs { return fixedRefs{err: errBase} },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
