package status_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

const (
	statusKey      = "status --porcelain=v2 --branch --ignored -z"
	revListHeadKey = "rev-list --count HEAD"
	zeroID         = "0000000000000000000000000000000000000000"
)

func porcelain(records ...string) cli.Result {
	return cli.Result{Stdout: strings.Join(records, "\x00") + "\x00"}
}

type parseCase struct {
	name      string
	records   []string
	branch    string
	upstream  string
	ahead     int
	behind    int
	entries   []status.Entry
	conflicts []string
}

func (tc parseCase) headersMatch(snap status.Snapshot) bool {
	return snap.Branch == tc.branch && snap.Upstream == tc.upstream &&
		snap.Ahead == tc.ahead && snap.Behind == tc.behind
}

func (tc parseCase) run(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		statusKey:      porcelain(tc.records...),
		revListHeadKey: {Stdout: "0\n"},
	}))
	snap, err := reader.Read("/repo", "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !tc.headersMatch(snap) {
		t.Fatalf("headers = %+v", snap)
	}
	assertEntries(t, snap.Entries, tc.entries)
	assertStrings(t, snap.Conflicts, tc.conflicts)
}

func TestReadParsesPorcelain(t *testing.T) {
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
			entries: []status.Entry{
				{Path: "staged.txt", Kind: status.KindModified},
				{Path: "worktree.txt", Kind: status.KindModified},
				{Path: "both.txt", Kind: status.KindModified},
				{Path: "new.txt", Kind: status.KindAdded},
				{Path: "gone.txt", Kind: status.KindDeleted},
				{Path: "type.txt", Kind: status.KindModified},
			},
		},
		{
			name: "path with spaces",
			records: []string{
				"1 .M N... 100644 100644 100644 a b my file.txt",
				"? dir with space/",
			},
			entries: []status.Entry{
				{Path: "my file.txt", Kind: status.KindModified},
				{Path: "dir with space/", Kind: status.KindUntracked},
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
			entries: []status.Entry{
				{Path: "new name.txt", Kind: status.KindRenamed},
				{Path: "copy.txt", Kind: status.KindRenamed},
				{Path: "after.txt", Kind: status.KindUntracked},
			},
		},
		{
			name:    "unmerged paths are conflicts reported as modified",
			records: []string{"u UU N... 100644 100644 100644 100644 a b c clash.txt"},
			entries: []status.Entry{{Path: "clash.txt", Kind: status.KindModified}},
			conflicts: []string{
				"clash.txt",
			},
		},
		{
			name:    "untracked and ignored directories are single entries",
			records: []string{"? build/", "! node_modules/"},
			entries: []status.Entry{
				{Path: "build/", Kind: status.KindUntracked},
				{Path: "node_modules/", Kind: status.KindIgnored},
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
	got []status.Entry,
	want []status.Entry,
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
