package untracked_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

func TestAPageTellsNewBinaryFilesFromText(t *testing.T) {
	cases := []pageCase{
		{
			name: "one of each", limit: 2, git: scriptedGit{list: out("a.txt\x00b.png\x00"), content: out(newContent)},
			want: scan.Page{Files: []scan.ChangedFile{textFile("a.txt"), binaryFile("b.png")}},
		},
		{
			name: "git does not start for the content", limit: 2, fail: "spawn",
			git: scriptedGit{list: out(newNames), content: reply{err: errors.New("spawn")}},
		},
		{
			name: "git cannot tell the content", limit: 2, fail: "fatal: read",
			git: scriptedGit{list: out(newNames), content: exit(128, "", "fatal: read")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
