package untracked_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

type fileCase struct {
	name  string
	diff  reply
	want  scan.ChangedFile
	found bool
	fail  string
}

func (tc fileCase) run(t *testing.T) {
	file, found, err := untracked.File(scriptedGit{diff: tc.diff}, "/r", newPath)
	requireFailure(t, err, tc.fail)
	if found != tc.found || !reflect.DeepEqual(file, tc.want) {
		t.Fatalf("file = %+v, %v; want %+v, %v", file, found, tc.want, tc.found)
	}
}

func TestFileMeasuresANewFile(t *testing.T) {
	counted := textFile(newPath)
	counted.Additions = 2
	counted.Hunks = []scan.HunkShape{{NewStart: 1, NewLines: 2}}
	cases := []fileCase{
		{
			name: "text", diff: exit(1, patchText+"new file mode 100644\n--- /dev/null\n+++ b/new.txt\n@@ -0,0 +1,2 @@\n+a\n+b\n", ""),
			want: counted, found: true,
		},
		{name: "empty", diff: exit(1, patchText+"new file mode 100644\n", ""), want: textFile(newPath), found: true},
		{
			name: "binary", diff: exit(1, patchText+"new file mode 100644\nBinary files /dev/null and b/new.txt differ\n", ""),
			want: binaryFile(newPath), found: true,
		},
		{name: "gone", diff: exit(1, "", "error: Could not access 'new.txt'")},
		{name: "unreadable", diff: exit(128, "", "fatal: read"), fail: "fatal: read"},
		{name: "git does not start", diff: reply{err: errors.New("spawn")}, fail: "spawn"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
