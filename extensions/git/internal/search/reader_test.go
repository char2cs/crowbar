package search_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/search/internal/hunk"
)

type searchCase struct {
	name          string
	setup         func(repo *fake.Repo)
	ref           string
	query         string
	opts          hunk.Options
	want          []hunk.Hit
	wantTruncated bool
	wantInvalid   bool
}

func edit(repo *fake.Repo) {
	repo.Write("a.txt", "a\nAlpha beta\ngamma\n")
}

func (tc searchCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	if tc.setup != nil {
		tc.setup(repo)
	}
	got, truncated, err := search.New(search.NewExecGit(repo)).Search(repo.Dir(), tc.ref, tc.query, tc.opts)
	if tc.wantInvalid {
		var invalid search.InvalidError
		if !errors.As(err, &invalid) {
			t.Fatalf("error = %v, want invalid", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if !slices.Equal(got, tc.want) || truncated != tc.wantTruncated {
		t.Fatalf("hits = %+v truncated=%v, want %+v truncated=%v", got, truncated, tc.want, tc.wantTruncated)
	}
}

func TestSearchMatching(t *testing.T) {
	alpha := []hunk.Hit{{Path: "a.txt", Side: hunk.SideNew, LineNumber: 2, Preview: "Alpha beta"}}
	cases := []searchCase{
		{name: "case insensitive by default", setup: edit, ref: "HEAD", query: "alpha", want: alpha},
		{name: "case sensitive misses", setup: edit, ref: "HEAD", query: "alpha", opts: hunk.Options{CaseSensitive: true}},
		{name: "literal query is not a pattern", setup: edit, ref: "HEAD", query: "a.b", opts: hunk.Options{CaseSensitive: true}},
		{
			name:  "regex",
			setup: edit,
			ref:   "HEAD",
			query: "^Al.*a$",
			opts:  hunk.Options{Regex: true, CaseSensitive: true},
			want:  alpha,
		},
		{name: "empty query", setup: edit, ref: "HEAD"},
		{name: "invalid pattern", ref: "HEAD", query: "(", opts: hunk.Options{Regex: true}, wantInvalid: true},
		{name: "ref is required", query: "a", wantInvalid: true},
		{name: "ref cannot be an option", ref: "--output=x", query: "a", wantInvalid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSearchUsesOnlyTheAllowedConfig(t *testing.T) {
	repo := fake.NewRepo(t)
	runner := search.NewExecGit(repo)
	if _, _, err := search.New(runner).Search(repo.Dir(), "HEAD", "a", hunk.Options{}); err != nil {
		t.Fatalf("search: %v", err)
	}
	want := []string{"-c core.quotePath=false diff -M --no-prefix -U3 HEAD --"}
	if !slices.Equal(runner.Calls(), want) {
		t.Fatalf("calls = %v, want %v", runner.Calls(), want)
	}
}

func TestSearchFailingDiffIsAnError(t *testing.T) {
	repo := fake.NewRepo(t)
	_, _, err := search.New(search.NewExecGit(repo)).Search(repo.Dir(), "nonexistent-ref", "a", hunk.Options{})
	if err == nil {
		t.Fatal("want an error for an unknown ref")
	}
}

func hit(
	path string,
	side string,
	line int,
	preview string,
) hunk.Hit {
	return hunk.Hit{Path: path, Side: side, LineNumber: line, Preview: preview}
}

func TestSearchReportsHits(t *testing.T) {
	cases := []searchCase{
		{
			name:  "removed line reports the old side",
			setup: func(repo *fake.Repo) { repo.Write("a.txt", "") },
			ref:   "HEAD",
			query: "a",
			opts:  hunk.Options{CaseSensitive: true},
			want:  []hunk.Hit{hit("a.txt", hunk.SideOld, 1, "a")},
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
			opts:  hunk.Options{CaseSensitive: true},
			want:  []hunk.Hit{hit("a.txt", hunk.SideNew, 2, "b")},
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
			want:  []hunk.Hit{hit("b.txt", hunk.SideNew, 2, "renamed line")},
		},
		{
			name: "unicode path stays unquoted",
			setup: func(repo *fake.Repo) {
				repo.Write("café.txt", "needle\n")
				repo.Git("add", "café.txt")
			},
			ref:   "HEAD",
			query: "needle",
			want:  []hunk.Hit{hit("café.txt", hunk.SideNew, 1, "needle")},
		},
		{
			name:          "limit truncates",
			setup:         func(repo *fake.Repo) { repo.Write("a.txt", "x1\nx2\nx3\n") },
			ref:           "HEAD",
			query:         "x",
			opts:          hunk.Options{Limit: 2},
			want:          []hunk.Hit{hit("a.txt", hunk.SideNew, 1, "x1"), hit("a.txt", hunk.SideNew, 2, "x2")},
			wantTruncated: true,
		},
		{
			name:          "long preview is cut on a rune boundary",
			setup:         func(repo *fake.Repo) { repo.Write("a.txt", strings.Repeat("é", 150)+"\n") },
			ref:           "HEAD",
			query:         "é",
			opts:          hunk.Options{Limit: 1},
			want:          []hunk.Hit{hit("a.txt", hunk.SideNew, 1, strings.Repeat("é", 100))},
			wantTruncated: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
