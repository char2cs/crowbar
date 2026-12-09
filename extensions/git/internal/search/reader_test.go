package search_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
)

type searchCase struct {
	name          string
	setup         func(repo *fake.Repo)
	ref           string
	query         string
	opts          search.Options
	want          []search.Hit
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
	alpha := []search.Hit{{Path: "a.txt", Side: search.SideNew, LineNumber: 2, Preview: "Alpha beta"}}
	cases := []searchCase{
		{name: "case insensitive by default", setup: edit, ref: "HEAD", query: "alpha", want: alpha},
		{name: "case sensitive misses", setup: edit, ref: "HEAD", query: "alpha", opts: search.Options{CaseSensitive: true}},
		{name: "literal query is not a pattern", setup: edit, ref: "HEAD", query: "a.b", opts: search.Options{CaseSensitive: true}},
		{
			name:  "regex",
			setup: edit,
			ref:   "HEAD",
			query: "^Al.*a$",
			opts:  search.Options{Regex: true, CaseSensitive: true},
			want:  alpha,
		},
		{name: "empty query", setup: edit, ref: "HEAD"},
		{name: "invalid pattern", ref: "HEAD", query: "(", opts: search.Options{Regex: true}, wantInvalid: true},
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
	if _, _, err := search.New(runner).Search(repo.Dir(), "HEAD", "a", search.Options{}); err != nil {
		t.Fatalf("search: %v", err)
	}
	want := []string{"-c core.quotePath=false diff -M --no-prefix -U3 HEAD --"}
	if !slices.Equal(runner.Calls(), want) {
		t.Fatalf("calls = %v, want %v", runner.Calls(), want)
	}
}

func TestSearchFailingDiffIsAnError(t *testing.T) {
	repo := fake.NewRepo(t)
	_, _, err := search.New(search.NewExecGit(repo)).Search(repo.Dir(), "nonexistent-ref", "a", search.Options{})
	if err == nil {
		t.Fatal("want an error for an unknown ref")
	}
}
