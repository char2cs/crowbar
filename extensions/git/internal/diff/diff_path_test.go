package diff_test

import "testing"

type headerPathCase struct {
	name   string
	header string
	want   string
}

func (tc headerPathCase) run(t *testing.T) {
	files := outlineOf(t, tc.header+"\n")
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if files[0].Path != tc.want {
		t.Fatalf("path = %q, want %q", files[0].Path, tc.want)
	}
}

func TestOutlineReadsThePathOfTheDiffHeader(t *testing.T) {
	cases := []headerPathCase{
		{name: "plain", header: "diff --git a/dir/f.txt b/dir/f.txt", want: "dir/f.txt"},
		{name: "quoted with an octal escape", header: `diff --git "a/\303\251.txt" "b/\303\251.txt"`, want: "é.txt"},
		{name: "quoted with a space", header: `diff --git "a/my file.txt" "b/my file.txt"`, want: "my file.txt"},
		{name: "no new side", header: "diff --git something", want: "something"},
		{name: "quote that cannot be unquoted", header: `diff --git "a/x" "b/\q"`, want: `"b/\q"`},
		{name: "unquoted side directory kept", header: "diff --git c/f.txt d/f.txt", want: "c/f.txt d/f.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type sidePathCase struct {
	name     string
	lines    string
	wantPath string
	wantOld  string
}

func (tc sidePathCase) run(t *testing.T) {
	files := outlineOf(t, tc.lines)
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if files[0].Path != tc.wantPath {
		t.Fatalf("path = %q, want %q", files[0].Path, tc.wantPath)
	}
	if files[0].OldPath != tc.wantOld {
		t.Fatalf("old path = %q, want %q", files[0].OldPath, tc.wantOld)
	}
}

func TestOutlineReadsRenameAndNewSidePaths(t *testing.T) {
	cases := []sidePathCase{
		{
			name:     "new side wins over the diff header",
			lines:    "diff --git a/x b/x\n+++ b/real.txt\n",
			wantPath: "real.txt",
		},
		{
			name:     "dev null new side is ignored",
			lines:    "diff --git a/gone.txt b/gone.txt\n+++ /dev/null\n",
			wantPath: "gone.txt",
		},
		{
			name:     "quoted rename",
			lines:    "diff --git a/x b/x\nrename from \"a b.txt\"\nrename to \"c d.txt\"\n",
			wantPath: "c d.txt",
			wantOld:  "a b.txt",
		},
		{
			name:     "quoted new side",
			lines:    "diff --git a/x b/x\n+++ \"b/\\303\\251.txt\"\n",
			wantPath: "é.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
