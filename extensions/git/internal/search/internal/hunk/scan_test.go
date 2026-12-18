package hunk_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/search/internal/hunk"
)

const sampleDiff = "diff --git a/a.txt b/a.txt\n" +
	"--- a.txt\n" +
	"+++ a.txt\n" +
	"@@ -1,2 +1,3 @@\n" +
	" keep needle\n" +
	"-old needle\n" +
	"+new needle\n" +
	"+other\n"

type scanCase struct {
	name          string
	output        string
	limit         int
	want          []hunk.Hit
	wantTruncated bool
}

func (tc scanCase) run(t *testing.T) {
	scan := &hunk.Scan{Match: func(line string) bool { return strings.Contains(line, "needle") }, Limit: tc.limit}
	scan.Run(tc.output)
	if !slices.Equal(scan.Hits, tc.want) || scan.Truncated != tc.wantTruncated {
		t.Fatalf("hits = %+v truncated=%v, want %+v truncated=%v", scan.Hits, scan.Truncated, tc.want, tc.wantTruncated)
	}
}

func TestScanRunRecordsMatchingLines(t *testing.T) {
	cases := []scanCase{
		{
			name:   "context removed and added lines",
			output: sampleDiff,
			want: []hunk.Hit{
				{Path: "a.txt", Side: hunk.SideNew, LineNumber: 1, Preview: "keep needle"},
				{Path: "a.txt", Side: hunk.SideOld, LineNumber: 2, Preview: "old needle"},
				{Path: "a.txt", Side: hunk.SideNew, LineNumber: 2, Preview: "new needle"},
			},
		},
		{
			name:          "limit truncates",
			output:        sampleDiff,
			limit:         1,
			want:          []hunk.Hit{{Path: "a.txt", Side: hunk.SideNew, LineNumber: 1, Preview: "keep needle"}},
			wantTruncated: true,
		},
		{name: "malformed hunk header is ignored", output: "diff --git a/a b/a\n+++ b/a\n@@ nope\n+needle\n"},
		{name: "empty output", output: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
