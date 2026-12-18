package diff_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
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

type fixedSides struct {
	texts side.Texts
	err   error
	got   [3]string
}

func (f *fixedSides) Read(
	_ string,
	ref string,
	path string,
	oldPath string,
) (
	texts side.Texts,
	err error,
) {
	f.got = [3]string{ref, path, oldPath}
	return f.texts, f.err
}

type actionCase struct {
	name   string
	action string
	values string
	bare   bool
	refs   func(base string) fixedRefs
	sides  *fixedSides
	want   string
	kind   guest.ErrorKind
}

func withBase(base string) fixedRefs {
	return fixedRefs{ref: base}
}

func (tc actionCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n2\n")
	repo.Write("a.txt", "a\nb\n")
	sides := tc.sides
	if sides == nil {
		sides = &fixedSides{}
	}
	refs := withBase
	if tc.refs != nil {
		refs = tc.refs
	}
	routes := diff.New(diff.NewExecGit(repo)).Actions(refs(base), sides)
	call := guest.Call{CWD: repo.Dir()}
	if tc.bare {
		call.CWD = ""
	}
	result, err := routes[tc.action](call, tc.values)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if !strings.Contains(result.Value, tc.want) {
		t.Fatalf("value = %s, want it to contain %s", result.Value, tc.want)
	}
}

func requireKind(
	t *testing.T,
	err error,
	kind guest.ErrorKind,
) {
	var failure guest.Error
	if !errors.As(err, &failure) || failure.Kind != kind {
		t.Fatalf("error = %v, want kind %s", err, kind)
	}
}

func TestActionsRouteBothIDs(t *testing.T) {
	repo := fake.NewRepo(t)
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{}, &fixedSides{})
	got := make([]string, 0, len(routes))
	for id := range routes {
		got = append(got, id)
	}
	slices.Sort(got)
	if want := []string{diff.ActionDiff, diff.ActionLog}; !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}

func TestLogActionCodec(t *testing.T) {
	const record = "\x1eabc123\nabc\nsubject\nbody\n\x1fAda\nada@example.com\n2024-05-06T07:08:09Z"
	routes := diff.New(diff.NewFixedGit(cli.Result{Stdout: record})).Actions(fixedRefs{}, &fixedSides{})
	result, err := routes[diff.ActionLog](guest.Call{CWD: "/repo"}, `{"limit":5,"skip":1}`)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	const want = `[{"hash":"abc123","shortHash":"abc","message":"subject","description":"body",` +
		`"author":"Ada","email":"ada@example.com","date":"2024-05-06T07:08:09Z"}]`
	if result.Value != want {
		t.Fatalf("value = %s, want %s", result.Value, want)
	}
}

func TestDiffActionServesTheUIPayloads(t *testing.T) {
	cases := []actionCase{
		{
			name: "files of the working tree", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"files"}`,
			want:   `"path":"a.txt","status":"modified","additions":1,"deletions":0`,
		},
		{
			name: "outline of the working tree", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"outline"}`,
			want:   `"hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":2}]`,
		},
		{
			name: "patch with a line limit", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"patch","path":"a.txt","maxLines":500}`,
			want:   `"truncated":false`,
		},
		{
			name: "sides", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"sides","path":"a.ts","oldPath":"old.ts"}`,
			sides:  &fixedSides{},
			want:   `{"old":null,"new":null}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiffActionRefuses(t *testing.T) {
	cases := []actionCase{
		{name: "unknown view", action: diff.ActionDiff, values: `{"view":"blame"}`, kind: guest.KindInvalid},
		{name: "option as commit", action: diff.ActionDiff, values: `{"view":"files","commit":"--all"}`, kind: guest.KindInvalid},
		{
			name: "base cannot be resolved", action: diff.ActionDiff, values: `{"view":"files"}`, kind: guest.KindFailed,
			refs: func(string) fixedRefs { return fixedRefs{err: errBase} },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSidesReceiveTheRenameAndTheResolvedRef(t *testing.T) {
	repo := fake.NewRepo(t)
	sides := &fixedSides{texts: side.Texts{}}
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{ref: "base"}, sides)
	_, err := routes[diff.ActionDiff](guest.Call{CWD: repo.Dir()}, `{"view":"sides","path":"n.ts","oldPath":"o.ts"}`)
	if err != nil {
		t.Fatalf("sides: %v", err)
	}
	if want := [3]string{"base", "n.ts", "o.ts"}; sides.got != want {
		t.Fatalf("sides got %v, want %v", sides.got, want)
	}
}

func TestLogActionServesThePages(t *testing.T) {
	cases := []actionCase{
		{name: "page", action: diff.ActionLog, values: `{"workspace":"ws-1","limit":1,"skip":0}`, want: `"message":"b.txt"`},
		{name: "defaults", action: diff.ActionLog, values: ``, want: `"hash"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestLogActionRepliesWithAJSONList(t *testing.T) {
	repo := fake.NewRepo(t)
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{}, &fixedSides{})
	result, err := routes[diff.ActionLog](guest.Call{CWD: repo.Dir()}, `{"limit":1}`)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	var commits []commit.Commit
	if err = guest.DecodeJSON([]byte(result.Value), &commits); err != nil || len(commits) != 1 {
		t.Fatalf("log value = %s (%v)", result.Value, err)
	}
}
