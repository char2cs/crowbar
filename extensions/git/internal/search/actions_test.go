package search_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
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

type cannedGit struct {
	stdout string
}

func (c cannedGit) Run(
	_ string,
	_ ...string,
) (
	result cli.Result,
	err error,
) {
	return cli.Result{Stdout: c.stdout}, nil
}

func TestSearchActionCodec(t *testing.T) {
	const patch = "diff --git a.txt a.txt\n--- a.txt\n+++ a.txt\n@@ -1,1 +1,2 @@\n a\n+needle\n"
	routes := search.New(cannedGit{stdout: patch}).Actions(fixedRefs{ref: "HEAD"})
	result, err := routes[search.ActionSearch](guest.Call{CWD: "/repo"}, `{"query":"needle","caseSensitive":true}`)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	const want = `{"hits":[{"path":"a.txt","side":"new","lineNumber":2,"preview":"needle"}],"truncated":false}`
	if result.Value != want {
		t.Fatalf("value = %s, want %s", result.Value, want)
	}
}

func TestRequestRefusesWhatItCannotDecode(t *testing.T) {
	cases := []actionCase{
		{name: "no folder", values: `{"query":"x"}`, bare: true, kind: guest.KindInvalid},
		{name: "malformed values", values: `{`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
