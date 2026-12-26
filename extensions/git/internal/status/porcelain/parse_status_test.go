package porcelain_test

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

const (
	zeroID = "0000000000000000000000000000000000000000"
)

func porcelainOutput(records ...string) cli.Result {
	return cli.Result{Stdout: strings.Join(records, "\x00") + "\x00"}
}

type parseCase struct {
	name      string
	records   []string
	branch    string
	upstream  string
	ahead     int
	behind    int
	entries   []porcelain.Entry
	conflicts []string
}

func (tc parseCase) headersMatch(snap porcelain.Snapshot) bool {
	return snap.Branch == tc.branch && snap.Upstream == tc.upstream &&
		snap.Ahead == tc.ahead && snap.Behind == tc.behind
}

func (tc parseCase) run(t *testing.T) {
	snap := porcelain.ParseStatus(porcelainOutput(tc.records...).Stdout)
	if !tc.headersMatch(snap) {
		t.Fatalf("headers = %+v", snap)
	}
	assertEntries(t, snap.Entries, tc.entries)
	assertStrings(t, snap.Conflicts, tc.conflicts)
}

func TestParseStatusReadsPorcelain(t *testing.T) {
	cases := []parseCase{
		{
			name:     "branch headers",
			records:  []string{"# branch.oid " + zeroID, "# branch.head feature", "# branch.upstream origin/feature", "# branch.ab +2 -3"},
			branch:   "feature",
			upstream: "origin/feature",
			ahead:    2,
			behind:   3,
		},
		{
			name:    "malformed ahead behind",
			records: []string{"# branch.head main", "# branch.ab +x"},
			branch:  "main",
		},
		{
			name:    "detached head",
			records: []string{"# branch.head (detached)"},
			branch:  "(detached)",
		},
		{
			name: "staged and unstaged letters",
			records: []string{
				"1 M. N... 100644 100644 100644 a b staged.txt",
				"1 .M N... 100644 100644 100644 a b worktree.txt",
				"1 AM N... 000000 100644 100644 a b both.txt",
				"1 A. N... 000000 100644 100644 a b new.txt",
				"1 .D N... 100644 100644 000000 a b gone.txt",
				"1 T. N... 100644 120000 120000 a b type.txt",
			},
			entries: []porcelain.Entry{
				{Path: "staged.txt", Kind: porcelain.KindModified},
				{Path: "worktree.txt", Kind: porcelain.KindModified},
				{Path: "both.txt", Kind: porcelain.KindModified},
				{Path: "new.txt", Kind: porcelain.KindAdded},
				{Path: "gone.txt", Kind: porcelain.KindDeleted},
				{Path: "type.txt", Kind: porcelain.KindModified},
			},
		},
		{
			name: "path with spaces",
			records: []string{
				"1 .M N... 100644 100644 100644 a b my file.txt",
				"? dir with space/",
			},
			entries: []porcelain.Entry{
				{Path: "my file.txt", Kind: porcelain.KindModified},
				{Path: "dir with space/", Kind: porcelain.KindUntracked},
			},
		},
		{
			name: "rename and copy skip the original path",
			records: []string{
				"2 R. N... 100644 100644 100644 a b R100 new name.txt",
				"old name.txt",
				"2 C. N... 100644 100644 100644 a b C90 copy.txt",
				"source.txt",
				"? after.txt",
			},
			entries: []porcelain.Entry{
				{Path: "new name.txt", Kind: porcelain.KindRenamed},
				{Path: "copy.txt", Kind: porcelain.KindRenamed},
				{Path: "after.txt", Kind: porcelain.KindUntracked},
			},
		},
		{
			name:    "unmerged paths are conflicts reported as modified",
			records: []string{"u UU N... 100644 100644 100644 100644 a b c clash.txt"},
			entries: []porcelain.Entry{{Path: "clash.txt", Kind: porcelain.KindModified}},
			conflicts: []string{
				"clash.txt",
			},
		},
		{
			name:    "untracked and ignored directories are single entries",
			records: []string{"? build/", "! node_modules/"},
			entries: []porcelain.Entry{
				{Path: "build/", Kind: porcelain.KindUntracked},
				{Path: "node_modules/", Kind: porcelain.KindIgnored},
			},
		},
		{
			name: "short records are skipped",
			records: []string{
				"1 M.",
				"2 R. N... 100644",
				"u UU N...",
				"# unknown header",
				"",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func assertEntries(
	t *testing.T,
	got []porcelain.Entry,
	want []porcelain.Entry,
) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("entries = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entries[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func assertStrings(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestParseStatusKeepsNothingPointingIntoTheOutput(t *testing.T) {
	stdout := porcelainOutput(
		"# branch.head main",
		"# branch.upstream origin/main",
		"1 .M N... 100644 100644 100644 a b one.go",
		"2 R. N... 100644 100644 100644 a b R100 two.go",
		"was.go",
		"u UU N... 100644 100644 100644 100644 a b c three.go",
		"? four.go",
		"! five/",
	).Stdout

	snap := porcelain.ParseStatus(stdout)

	held := append([]string{snap.Branch, snap.Upstream}, snap.Conflicts...)
	for _, entry := range snap.Entries {
		held = append(held, entry.Path)
	}
	if want := 8; len(held) != want {
		t.Fatalf("held = %q, want %d strings", held, want)
	}
	first := uintptr(unsafe.Pointer(unsafe.StringData(stdout)))
	for _, text := range held {
		at := uintptr(unsafe.Pointer(unsafe.StringData(text)))
		if at >= first && at < first+uintptr(len(stdout)) {
			t.Errorf("%q points into the output", text)
		}
	}
}
