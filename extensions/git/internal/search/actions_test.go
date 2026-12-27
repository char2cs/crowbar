package search_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/search/hunk"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

var errBase = errors.New("no base")

type fixedRefs struct {
	ref string
	err error
}

func (f fixedRefs) Base(invocation.Call) (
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
	kind   problem.ErrorKind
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
	call := invocation.Call{CWD: repo.Dir()}
	if tc.bare {
		call.CWD = ""
	}
	result, err := search.New(search.NewExecGit(repo)).Actions(refs)[search.ActionSearch](call, tc.values)
	if tc.kind != "" {
		var failure problem.Error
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
			name: "options", values: `{"workspace":"ws-1","query":"ALPHA","regex":true,"caseSensitive":true}`,
			want: `"truncated":false`,
		},
		{
			name: "commit", values: `{"workspace":"ws-1","commit":"HEAD","query":"Alpha"}`,
			want: `"preview":"Alpha beta"`,
		},
		{name: "empty query", values: `{"query":""}`, want: `"hits":null`},
		{name: "bad pattern", values: `{"query":"(","regex":true}`, kind: problem.KindInvalid},
		{name: "option as commit", values: `{"query":"x","commit":"--all"}`, kind: problem.KindInvalid},
		{
			name: "base unresolved", values: `{"query":"x"}`, kind: problem.KindFailed,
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

func (c cannedGit) Stream(
	_ string,
	out io.Writer,
	_ ...string,
) (
	result cli.Result,
	err error,
) {
	return process.Replay(out, cli.Result{Stdout: c.stdout}, nil)
}

func TestSearchActionCodec(t *testing.T) {
	const patch = "diff --git a.txt a.txt\n--- a.txt\n+++ a.txt\n@@ -1,1 +1,2 @@\n a\n+needle\n"
	routes := search.New(cannedGit{stdout: patch}).Actions(fixedRefs{ref: "HEAD"})
	result, err := routes[search.ActionSearch](invocation.Call{CWD: "/repo"}, `{"query":"needle","caseSensitive":true}`)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	const want = `{"hits":[{"path":"a.txt","side":"new","lineNumber":2,"preview":"needle"}],"truncated":false}`
	if result.Value != want {
		t.Fatalf("value = %s, want %s", result.Value, want)
	}
}

func TestSearchForAWordOnEveryLineOfALargeDiffAnswersItsFirstMatches(t *testing.T) {
	patch := "diff --git a b\n+++ b\n@@ -0,0 +1,100000 @@\n" + strings.Repeat("+compute\n", 100_000)
	routes := search.New(cannedGit{stdout: patch}).Actions(fixedRefs{ref: "HEAD"})

	result, err := routes[search.ActionSearch](invocation.Call{CWD: "/repo"}, `{"query":"compute"}`)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if got := strings.Count(result.Value, `"lineNumber"`); got != hunk.MostHits {
		t.Fatalf("matches = %d, want %d", got, hunk.MostHits)
	}
	if !strings.HasSuffix(result.Value, `"truncated":true}`) {
		t.Fatal("the answer does not say there are more matches")
	}
}

func TestRequestRefusesWhatItCannotDecode(t *testing.T) {
	cases := []actionCase{
		{name: "no folder", values: `{"query":"x"}`, bare: true, kind: problem.KindInvalid},
		{name: "malformed values", values: `{`, kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
