package scan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

type pathCase struct {
	name    string
	text    string
	want    string
	wantOld string
}

func (tc pathCase) run(t *testing.T) {
	files := scan.FilesOf(t, tc.text)
	if len(files) != 1 {
		t.Fatalf("files = %+v, want one", files)
	}
	if got := files[0]; got.Path != tc.want || got.OldPath != tc.wantOld {
		t.Fatalf("path = %q from %q, want %q from %q", got.Path, got.OldPath, tc.want, tc.wantOld)
	}
}

func TestThePathIsReadFromEveryFormOfTheHeader(t *testing.T) {
	cases := []pathCase{
		{name: "plain", text: "diff --git a/dir/f.go b/dir/f.go\n", want: "dir/f.go"},
		{name: "with spaces", text: "diff --git a/my file b/my file\n--- a/my file\t\n+++ b/my file\t\n", want: "my file"},
		{name: "holding what separates the sides", text: "diff --git a/x b/y b/x b/y\n", want: "x b/y"},
		{name: "quoted", text: `diff --git "a/sp\tace.go" "b/sp\tace.go"` + "\n", want: "sp\tace.go"},
		{name: "quoted with an octal escape", text: `diff --git "a/\303\251.txt" "b/\303\251.txt"` + "\n", want: "é.txt"},
		{name: "a quote that cannot be read", text: `diff --git "a/x" "b/\q"` + "\n", want: `"b/\q"`},
		{name: "without sides", text: "diff --git something\n", want: "something"},
		{name: "the new side wins", text: "diff --git a/x b/x\n+++ b/real.txt\n", want: "real.txt"},
		{name: "no new side", text: "diff --git a/gone.txt b/gone.txt\n+++ /dev/null\n", want: "gone.txt"},
		{
			name: "a quoted rename",
			text: "diff --git a/x b/x\nrename from \"a b.txt\"\nrename to \"c d.txt\"\n",
			want: "c d.txt", wantOld: "a b.txt",
		},
		{name: "a quoted new side", text: "diff --git a/x b/x\n+++ \"b/\\303\\251.txt\"\n", want: "é.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
