package diff_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	fault "github.com/char2cs/crowbar/extensions/git/internal/side/fault"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/excerpt"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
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

func encodedImage() *string {
	value := "T0xE"
	return &value
}

type fixedSides struct {
	texts source.Texts
	chunk source.ImageChunk
	err   error
	got   [3]string
}

func (f *fixedSides) Read(
	_ string,
	ref string,
	path string,
	oldPath string,
) (
	texts source.Texts,
	err error,
) {
	f.got = [3]string{ref, path, oldPath}
	return f.texts, f.err
}

func (f *fixedSides) Images(
	_ string,
	ref string,
	path string,
	oldPath string,
	which string,
	offset int,
) (
	chunk source.ImageChunk,
	err error,
) {
	f.got = [3]string{ref, path, oldPath}
	if which != "old" || offset != 3 {
		return source.ImageChunk{}, f.err
	}
	return f.chunk, f.err
}

type actionCase struct {
	name   string
	action string
	values string
	bare   bool
	refs   func(base string) fixedRefs
	sides  *fixedSides
	want   string
	kind   problem.ErrorKind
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
	call := invocation.Call{CWD: repo.Dir()}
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
	kind problem.ErrorKind,
) {
	t.Helper()
	var failure problem.Error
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
	result, err := routes[diff.ActionLog](invocation.Call{CWD: "/repo"}, `{"limit":5,"skip":1}`)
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
			want: `{"path":"a.txt","status":"modified","additions":1,"deletions":0,` +
				`"hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":2}],"isPartial":false,"isBinary":false}`,
		},
		{
			name: "only what is not committed yet", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"files","uncommitted":true}`,
			refs:   func(string) fixedRefs { return fixedRefs{err: errBase} },
			want:   `{"files":[`,
		},
		{
			name: "the files after a place", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"files","from":{"path":"b.txt"}}`,
			want:   `{"files":[{"path":"b.txt"`,
		},
		{
			name: "the new files after a place", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"files","from":{"path":"b.txt","untracked":true}}`,
			want:   `{"files":[],"next":null}`,
		},
		{
			name: "one file", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"file","path":"b.txt"}`,
			want:   `{"files":[{"path":"b.txt"`,
		},
		{
			name: "one file that did not change", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"file","path":"c.txt"}`,
			want:   `{"files":[],"next":null}`,
		},
		{
			name: "the lines around a place", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"excerpt","path":"a.txt","side":"new","startLine":2,"line":2}`,
			want:   `@@ -1,1 +1,2 @@\n a\n+b\n`,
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
		{
			name: "images", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"images","path":"a.png","side":"old","offset":3}`,
			sides:  &fixedSides{chunk: source.ImageChunk{Data: encodedImage(), Next: 6}},
			want:   `{"data":"T0xE","next":6,"too_large":false}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiffActionRefuses(t *testing.T) {
	cases := []actionCase{
		{name: "unknown view", action: diff.ActionDiff, values: `{"view":"blame"}`, kind: problem.KindInvalid},
		{name: "option as commit", action: diff.ActionDiff, values: `{"view":"files","commit":"--all"}`, kind: problem.KindInvalid},
		{
			name: "base cannot be resolved", action: diff.ActionDiff, values: `{"view":"files"}`, kind: problem.KindFailed,
			refs: func(string) fixedRefs { return fixedRefs{err: errBase} },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSidesReceiveTheRenameAndTheResolvedRef(t *testing.T) {
	repo := fake.NewRepo(t)
	sides := &fixedSides{texts: source.Texts{}}
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{ref: "base"}, sides)
	_, err := routes[diff.ActionDiff](invocation.Call{CWD: repo.Dir()}, `{"view":"sides","path":"n.ts","oldPath":"o.ts"}`)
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
	result, err := routes[diff.ActionLog](invocation.Call{CWD: repo.Dir()}, `{"limit":1}`)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	var commits []commit.Commit
	if err = codec.DecodeJSON([]byte(result.Value), &commits); err != nil || len(commits) != 1 {
		t.Fatalf("log value = %s (%v)", result.Value, err)
	}
}

func TestFailuresMapToGuestKinds(t *testing.T) {
	const sidesValues = `{"view":"sides","path":"x"}`
	cases := []actionCase{
		{name: "patch without a path", action: diff.ActionDiff, values: `{"view":"patch"}`, kind: problem.KindInvalid},
		{
			name: "sides invalid", action: diff.ActionDiff, values: sidesValues, kind: problem.KindInvalid,
			sides: &fixedSides{err: fault.InvalidError{Reason: "path leaves the repository"}},
		},
		{
			name: "sides not regular", action: diff.ActionDiff, values: sidesValues, kind: problem.KindRefused,
			sides: &fixedSides{err: fault.NotRegularError{Path: "x"}},
		},
		{
			name: "sides too large", action: diff.ActionDiff, values: sidesValues, kind: problem.KindFailed,
			sides: &fixedSides{err: fault.TooLargeError{Path: "x"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func readPage(
	reader diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.Page(dir, ref, scan.Position{}, 1)
	return err
}

func readWindow(
	reader diff.Reader,
	dir string,
	ref string,
) error {
	_, _, err := reader.Window(dir, ref, 0, 1)
	return err
}

func readFile(
	reader diff.Reader,
	dir string,
	ref string,
) error {
	_, _, err := reader.File(dir, ref, "a.txt")
	return err
}

func readExcerpt(
	reader diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.Excerpt(dir, ref, "a.txt", "", excerpt.Place{})
	return err
}

func readPatch(
	reader diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.Patch(dir, ref, "a.txt", "", hunk.Span{})
	return err
}

type read func(
	reader diff.Reader,
	dir string,
	ref string,
) error

type namedRead struct {
	name string
	read read
}

func namedReads() []namedRead {
	return []namedRead{
		{name: "page", read: readPage},
		{name: "window", read: readWindow},
		{name: "file", read: readFile},
		{name: "patch", read: readPatch},
		{name: "excerpt", read: readExcerpt},
	}
}

type unusableRefCase struct {
	name string
	read read
	ref  string
}

func unusableRefCases() (cases []unusableRefCase) {
	refs := map[string]string{"empty": "", "option": "--output=/tmp/x"}
	for _, named := range namedReads() {
		for label, ref := range refs {
			cases = append(cases, unusableRefCase{name: named.name + " " + label, read: named.read, ref: ref})
		}
	}
	return cases
}

func (tc unusableRefCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	var invalid arg.InvalidError
	if err := tc.read(diff.New(git), "/repo", tc.ref); !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want an invalid error", err)
	}
	if len(git.Calls()) != 0 {
		t.Fatalf("git ran for an unusable ref: %v", git.Calls())
	}
}

func TestReadsRefuseAnUnusableRef(t *testing.T) {
	for _, tc := range unusableRefCases() {
		t.Run(tc.name, tc.run)
	}
}

func (tc namedRead) runOnRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	var failure *cli.GitError
	if err := tc.read(diff.New(diff.NewExecGit(repo)), repo.Dir(), "no-such-ref"); !errors.As(err, &failure) {
		t.Fatalf("error = %v, want a git error", err)
	}
}

func TestReadsReportGitFailures(t *testing.T) {
	for _, tc := range namedReads() {
		t.Run(tc.name, tc.runOnRepository)
	}
}

func (tc namedRead) runBroken(t *testing.T) {
	broken := diff.NewBrokenGit(errors.New("spawn failed"))
	if err := tc.read(diff.New(broken), "/repo", "base"); err == nil {
		t.Fatal("read succeeded on a failing process")
	}
}

func TestReadsReportProcessFailures(t *testing.T) {
	for _, tc := range namedReads() {
		t.Run(tc.name, tc.runBroken)
	}
}

type resolveCase struct {
	name    string
	refs    fixedRefs
	commit  string
	want    string
	wantErr bool
}

func (tc resolveCase) run(t *testing.T) {
	got, err := arg.Resolve(tc.refs, invocation.Call{}, tc.commit)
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

func TestRequestRefusesWhatItCannotDecode(t *testing.T) {
	cases := []actionCase{
		{name: "diff without a folder", action: diff.ActionDiff, bare: true, values: `{"view":"files"}`, kind: problem.KindInvalid},
		{name: "log without a folder", action: diff.ActionLog, bare: true, values: `{}`, kind: problem.KindInvalid},
		{name: "malformed diff values", action: diff.ActionDiff, values: `{`, kind: problem.KindInvalid},
		{name: "malformed log values", action: diff.ActionLog, values: `[`, kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCommitScopeReadsTheCommitRange(t *testing.T) {
	cases := []actionCase{
		{
			name: "files of a commit", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","commit":"HEAD","view":"files"}`,
			want:   `"path":"b.txt","status":"added"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func largeAnswer(
	t *testing.T,
	routes map[string]route.ActionFunc,
	branch string,
	values string,
) {
	t.Helper()
	result, err := routes[diff.ActionDiff](invocation.Call{CWD: branch}, values)
	if err != nil {
		t.Fatalf("%s %s: %v", branch, values, err)
	}
	if len(result.Value) < diff.LargeFiles {
		t.Fatalf("%s %s: the answer has %d bytes", branch, values, len(result.Value))
	}
}

func TestDiffActionCodecAnswersLargeDiffsOfManyBranchesInItsMemory(t *testing.T) {
	routes := diff.New(diff.LargeGit{}).Actions(fixedRefs{ref: "base"}, &fixedSides{})
	for _, branch := range strings.Split("abcdefgh", "") {
		largeAnswer(t, routes, branch, `{"view":"files"}`)
		largeAnswer(t, routes, branch, `{"view":"patch","path":"`+diff.LargePath+`"}`)
	}
}
