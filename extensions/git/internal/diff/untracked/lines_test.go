package untracked_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

func TestAPageCountsTheLinesOfNewFiles(t *testing.T) {
	long := textFile("a.txt")
	long.Additions = 12
	list := out("a.txt\x00d.txt\x00")
	cases := []pageCase{
		{
			name: "a file with lines and an empty one", limit: 2, git: scriptedGit{list: list, lines: out("a.txt\x0012\n")},
			want: scan.Page{Files: []scan.ChangedFile{long, textFile("d.txt")}},
		},
		{
			name: "only empty ones", limit: 2, git: scriptedGit{list: list, lines: exit(1, "", "")},
			want: scan.Page{Files: []scan.ChangedFile{textFile("a.txt"), textFile("d.txt")}},
		},
		{
			name: "git does not start for the lines", limit: 2, fail: "spawn",
			git: scriptedGit{list: list, lines: reply{err: errors.New("spawn")}},
		},
		{
			name: "git cannot count", limit: 2, fail: "fatal: read",
			git: scriptedGit{list: list, lines: exit(128, "", "fatal: read")},
		},
		{
			name: "git says something else", limit: 2, fail: "lines of new files",
			git: scriptedGit{list: list, lines: out("a.txt\x00many\n")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
