package hunk_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/search/hunk"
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
	want          []hunk.Hit
	wantTruncated bool
}

func (tc scanCase) run(t *testing.T) {
	scan := hunk.NewScan(func(line []byte) bool { return bytes.Contains(line, []byte("needle")) })
	_, err := scan.Write([]byte(tc.output))
	if errors.Is(err, output.ErrEnough) != tc.wantTruncated {
		t.Fatalf("err = %v, want the scan to stop: %v", err, tc.wantTruncated)
	}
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
		{name: "malformed hunk header is ignored", output: "diff --git a/a b/a\n+++ b/a\n@@ nope\n+needle\n"},
		{name: "empty output", output: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type mostHitsCase struct {
	name  string
	lines int
	want  int
	stops bool
}

func (tc mostHitsCase) run(t *testing.T) {
	scan := hunk.NewScan(func([]byte) bool { return true })
	_, err := scan.Write([]byte("diff --git a b\n+++ b\n@@ -0,0 +1,100000 @@\n" + strings.Repeat("+compute\n", tc.lines)))
	if errors.Is(err, output.ErrEnough) != tc.stops || scan.Truncated != tc.stops {
		t.Fatalf("err = %v truncated = %v, want the scan to stop: %v", err, scan.Truncated, tc.stops)
	}
	if len(scan.Hits) != tc.want {
		t.Fatalf("hits = %d, want %d", len(scan.Hits), tc.want)
	}
}

func TestScanStopsAtTheMostHitsAnAnswerHolds(t *testing.T) {
	cases := []mostHitsCase{
		{name: "one short of the most", lines: hunk.MostHits - 1, want: hunk.MostHits - 1},
		{name: "a word on every line of a large diff", lines: 100_000, want: hunk.MostHits, stops: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
