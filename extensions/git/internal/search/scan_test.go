package search_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
)

func hit(
	path string,
	side string,
	line int,
	preview string,
) search.Hit {
	return search.Hit{Path: path, Side: side, LineNumber: line, Preview: preview}
}

func TestSearchReportsHits(t *testing.T) {
	cases := []searchCase{
		{
			name:  "removed line reports the old side",
			setup: func(repo *fake.Repo) { repo.Write("a.txt", "") },
			ref:   "HEAD",
			query: "a",
			opts:  search.Options{CaseSensitive: true},
			want:  []search.Hit{hit("a.txt", search.SideOld, 1, "a")},
		},
		{
			name: "context line counts on the new side",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "a\nb\nc\n")
				repo.Git("commit", "--quiet", "-am", "more")
				repo.Write("a.txt", "a\nb\nc\nd\n")
			},
			ref:   "HEAD",
			query: "b",
			opts:  search.Options{CaseSensitive: true},
			want:  []search.Hit{hit("a.txt", search.SideNew, 2, "b")},
		},
		{
			name: "renamed file hits carry the new path",
			setup: func(repo *fake.Repo) {
				repo.Git("mv", "a.txt", "b.txt")
				repo.Write("b.txt", "a\nrenamed line\n")
				repo.Git("add", "b.txt")
			},
			ref:   "HEAD",
			query: "renamed",
			want:  []search.Hit{hit("b.txt", search.SideNew, 2, "renamed line")},
		},
		{
			name: "unicode path stays unquoted",
			setup: func(repo *fake.Repo) {
				repo.Write("café.txt", "needle\n")
				repo.Git("add", "café.txt")
			},
			ref:   "HEAD",
			query: "needle",
			want:  []search.Hit{hit("café.txt", search.SideNew, 1, "needle")},
		},
		{
			name:          "limit truncates",
			setup:         func(repo *fake.Repo) { repo.Write("a.txt", "x1\nx2\nx3\n") },
			ref:           "HEAD",
			query:         "x",
			opts:          search.Options{Limit: 2},
			want:          []search.Hit{hit("a.txt", search.SideNew, 1, "x1"), hit("a.txt", search.SideNew, 2, "x2")},
			wantTruncated: true,
		},
		{
			name:          "long preview is cut on a rune boundary",
			setup:         func(repo *fake.Repo) { repo.Write("a.txt", strings.Repeat("é", 150)+"\n") },
			ref:           "HEAD",
			query:         "é",
			opts:          search.Options{Limit: 1},
			want:          []search.Hit{hit("a.txt", search.SideNew, 1, strings.Repeat("é", 100))},
			wantTruncated: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
