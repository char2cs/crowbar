package porcelain_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

const (
	zeroID = "0000000000000000000000000000000000000000"
)

func scanned(
	t *testing.T,
	records []string,
) (
	snap porcelain.Snapshot,
	entries []porcelain.Entry,
) {
	t.Helper()
	scan := porcelain.NewSnapshotScan(func(entry porcelain.Entry) { entries = append(entries, entry) })
	if _, err := scan.Write([]byte(strings.Join(records, "\x00") + "\x00")); err != nil {
		t.Fatal(err)
	}
	return scan.Snapshot(), entries
}

type parseCase struct {
	name     string
	records  []string
	branch   string
	upstream string
	ahead    int
	behind   int
	entries  []porcelain.Entry
}

func (tc parseCase) headersMatch(snap porcelain.Snapshot) bool {
	return snap.Branch == tc.branch && snap.Upstream == tc.upstream &&
		snap.Ahead == tc.ahead && snap.Behind == tc.behind
}

func (tc parseCase) run(t *testing.T) {
	snap, entries := scanned(t, tc.records)
	if !tc.headersMatch(snap) {
		t.Fatalf("headers = %+v", snap)
	}
	assertEntries(t, entries, tc.entries)
}

func TestASnapshotReadsPorcelain(t *testing.T) {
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
			entries: []porcelain.Entry{{Path: "clash.txt", Kind: porcelain.KindModified, Conflicted: true}},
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
