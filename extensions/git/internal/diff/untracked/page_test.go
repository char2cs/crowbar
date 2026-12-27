package untracked_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

const (
	newNames   = "a.txt\x00b.png\x00c.txt\x00d.txt\x00"
	newContent = "i/      w/lf    attr/                 \ta.txt\x00" +
		"i/      w/-text attr/                 \tb.png\x00"
)

type pageCase struct {
	name  string
	git   scriptedGit
	from  string
	limit int
	want  scan.Page
	fail  string
}

func (tc pageCase) run(t *testing.T) {
	page, err := untracked.Page(tc.git, "/r", tc.from, tc.limit)
	requireFailure(t, err, tc.fail)
	if !reflect.DeepEqual(page, tc.want) {
		t.Fatalf("page = %+v, want %+v", page, tc.want)
	}
}

func textFile(path string) scan.ChangedFile {
	return scan.ChangedFile{Path: path, Status: scan.StatusUntracked, Hunks: []scan.HunkShape{}}
}

func binaryFile(path string) (file scan.ChangedFile) {
	file = textFile(path)
	file.IsBinary, file.Additions, file.Deletions = true, -1, -1
	return file
}

func newAt(path string) *scan.Position {
	return &scan.Position{Path: path, Untracked: true}
}

func TestPageListsNewFilesFromAPlaceOn(t *testing.T) {
	git := scriptedGit{list: out(newNames), content: out(newContent)}
	cases := []pageCase{
		{name: "no new files", limit: 2, want: scan.Page{Files: []scan.ChangedFile{}}},
		{
			name: "the first ones", git: git, limit: 2,
			want: scan.Page{Files: []scan.ChangedFile{textFile("a.txt"), binaryFile("b.png")}, Next: newAt("c.txt")},
		},
		{
			name: "the last ones", git: git, from: "c.txt", limit: 2,
			want: scan.Page{Files: []scan.ChangedFile{textFile("c.txt"), textFile("d.txt")}},
		},
		{
			name: "from a file that has gone", git: git, from: "c.old", limit: 1,
			want: scan.Page{Files: []scan.ChangedFile{textFile("c.txt")}, Next: newAt("d.txt")},
		},
		{name: "no room", git: git, want: scan.Page{Files: []scan.ChangedFile{}, Next: newAt("a.txt")}},
		{name: "git does not start", git: scriptedGit{list: reply{err: errors.New("spawn")}}, limit: 2, fail: "spawn"},
		{name: "git cannot list", git: scriptedGit{list: exit(128, "", "fatal: list")}, limit: 2, fail: "fatal: list"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
