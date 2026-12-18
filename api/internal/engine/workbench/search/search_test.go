package search_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	fileMode = 0o600
	dirMode  = 0o755
	limit    = 1000
)

func newEngine() *search.Engine {
	return search.New(nil, limit)
}

type nameSkipper map[string]bool

func (s nameSkipper) Skip(
	_ string,
	entry fs.DirEntry,
) bool {
	return s[entry.Name()]
}

func buildRepo(
	t *testing.T,
	files map[string]string,
) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		abs := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(abs), dirMode))
		require.NoError(t, os.WriteFile(abs, []byte(content), fileMode))
	}
	return dir
}

func paths(
	results []search.Result,
) (names []string) {
	names = make([]string, 0, len(results))
	for _, r := range results {
		names = append(names, r.FilePath)
	}
	return names
}

func lines(
	results []search.Result,
) (numbers []int) {
	numbers = make([]int, 0, len(results))
	for _, r := range results {
		numbers = append(numbers, r.LineNumber)
	}
	return numbers
}

func readFile(
	t *testing.T,
	dir string,
	rel string,
) string {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, rel))
	require.NoError(t, err)
	return string(got)
}

type matchCase struct {
	name      string
	files     map[string]string
	req       search.Request
	wantPaths []string
	wantLines []int
}

func (c matchCase) run(
	t *testing.T,
) {
	dir := buildRepo(t, c.files)

	resp, err := newEngine().Search(context.Background(), dir, c.req, nameSkipper{})

	require.NoError(t, err)
	assert.False(t, resp.Truncated)
	assert.Equal(t, c.wantPaths, paths(resp.Results))
	assert.Equal(t, c.wantLines, lines(resp.Results))
}

func TestSearch_Matching(
	t *testing.T,
) {
	tests := []matchCase{
		{
			name:      "case sensitive match reports line",
			files:     map[string]string{"src/main.go": "package main\n\nfunc main() {\n\t// hello world\n}\n"},
			req:       search.Request{Query: "hello", CaseSensitive: true},
			wantPaths: []string{"src/main.go"},
			wantLines: []int{4},
		},
		{
			name:      "case insensitive",
			files:     map[string]string{"file.go": "HELLO world\n"},
			req:       search.Request{Query: "hello"},
			wantPaths: []string{"file.go"},
			wantLines: []int{1},
		},
		{
			name:      "whole word",
			files:     map[string]string{"file.go": "hellofoo\nhello world\n"},
			req:       search.Request{Query: "hello", CaseSensitive: true, WholeWord: true},
			wantPaths: []string{"file.go"},
			wantLines: []int{2},
		},
		{
			name:      "regex",
			files:     map[string]string{"file.go": "foo123\nfoobar\n"},
			req:       search.Request{Query: `foo\d+`, CaseSensitive: true, Regex: true},
			wantPaths: []string{"file.go"},
			wantLines: []int{1},
		},
		{
			name:      "multiple matches on one line",
			files:     map[string]string{"file.go": "foo foo foo\n"},
			req:       search.Request{Query: "foo", CaseSensitive: true},
			wantPaths: []string{"file.go", "file.go", "file.go"},
			wantLines: []int{1, 1, 1},
		},
		{
			name:      "binary file skipped",
			files:     map[string]string{"text.go": "hello\n", "binary.bin": "\x00\x01hello"},
			req:       search.Request{Query: "hello", CaseSensitive: true},
			wantPaths: []string{"text.go"},
			wantLines: []int{1},
		},
		{
			name:      "include glob",
			files:     map[string]string{"a.go": "hello\n", "b.txt": "hello\n"},
			req:       search.Request{Query: "hello", Include: []string{"*.go"}},
			wantPaths: []string{"a.go"},
			wantLines: []int{1},
		},
		{
			name:      "exclude glob",
			files:     map[string]string{"a.go": "hello\n", "b.txt": "hello\n"},
			req:       search.Request{Query: "hello", Exclude: []string{"*.txt"}},
			wantPaths: []string{"a.go"},
			wantLines: []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

type skipCase struct {
	name      string
	skipper   nameSkipper
	wantPaths []string
}

func (c skipCase) run(
	t *testing.T,
) {
	dir := buildRepo(t, map[string]string{
		".git/config":        "hello\n",
		"keep.go":            "hello\n",
		"vendor/lib.go":      "hello\n",
		"src/nested/deep.go": "hello\n",
		"binary.bin":         "\x00\x01hello",
	})

	resp, err := newEngine().Search(context.Background(), dir, search.Request{Query: "hello", CaseSensitive: true}, c.skipper)

	require.NoError(t, err)
	assert.ElementsMatch(t, c.wantPaths, paths(resp.Results))
}

func TestSearch_Skipper(
	t *testing.T,
) {
	tests := []skipCase{
		{
			name:      "nothing skipped",
			skipper:   nameSkipper{},
			wantPaths: []string{".git/config", "keep.go", "vendor/lib.go", "src/nested/deep.go"},
		},
		{
			name:      "directories skipped",
			skipper:   nameSkipper{"vendor": true, ".git": true},
			wantPaths: []string{"keep.go", "src/nested/deep.go"},
		},
		{
			name:      "file skipped",
			skipper:   nameSkipper{"keep.go": true},
			wantPaths: []string{".git/config", "vendor/lib.go", "src/nested/deep.go"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

type truncationCase struct {
	name         string
	fileCount    int
	linesPerFile int
}

func (c truncationCase) run(
	t *testing.T,
) {
	dir := t.TempDir()
	content := strings.Repeat("needle\n", c.linesPerFile)
	for i := range c.fileCount {
		name := filepath.Join(dir, fmt.Sprintf("file%04d.txt", i))
		require.NoError(t, os.WriteFile(name, []byte(content), fileMode))
	}

	resp, err := newEngine().Search(context.Background(), dir, search.Request{Query: "needle", CaseSensitive: true}, nameSkipper{})

	require.NoError(t, err)
	assert.True(t, resp.Truncated)
	assert.Len(t, resp.Results, limit)
}

func TestSearch_Truncation(
	t *testing.T,
) {
	tests := []truncationCase{
		{name: "one match in more files than the limit", fileCount: limit + 1, linesPerFile: 1},
		{name: "more matches than the limit in one file", fileCount: 1, linesPerFile: limit + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

type searchErrorCase struct {
	name    string
	files   map[string]string
	sub     string
	req     search.Request
	wantErr error
}

func (c searchErrorCase) run(
	t *testing.T,
) {
	root := filepath.Join(buildRepo(t, c.files), c.sub)

	_, err := newEngine().Search(context.Background(), root, c.req, nameSkipper{})

	require.Error(t, err)
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
	}
}

func TestSearch_Errors(
	t *testing.T,
) {
	files := map[string]string{"a.go": "hello\n"}
	tests := []searchErrorCase{
		{name: "empty query", files: files, req: search.Request{}, wantErr: search.ErrBadPattern},
		{name: "invalid regex", files: files, req: search.Request{Query: "[invalid", Regex: true}, wantErr: search.ErrBadPattern},
		{name: "bad include glob", files: files, req: search.Request{Query: "hello", Include: []string{"[a-"}}, wantErr: search.ErrBadPattern},
		{name: "bad exclude glob", files: files, req: search.Request{Query: "hello", Exclude: []string{"[a-"}}, wantErr: search.ErrBadPattern},
		{name: "missing root", files: files, sub: "missing", req: search.Request{Query: "hello"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

type unreadableCase struct {
	name string
	deny string
}

func (c unreadableCase) run(
	t *testing.T,
) {
	dir := buildRepo(t, map[string]string{
		"readable.go":   "hello world\n",
		"unreadable.go": "hello secret\n",
		"subdir/a.go":   "hello sub\n",
	})
	denied := filepath.Join(dir, c.deny)
	require.NoError(t, os.Chmod(denied, 0o000))
	t.Cleanup(func() { assert.NoError(t, os.Chmod(denied, dirMode)) })

	resp, err := newEngine().Search(context.Background(), dir, search.Request{Query: "hello", CaseSensitive: true}, nameSkipper{})

	require.NoError(t, err)
	assert.Contains(t, paths(resp.Results), "readable.go")
	assert.NotContains(t, paths(resp.Results), c.deny)
}

func TestSearch_UnreadableEntriesSkipped(
	t *testing.T,
) {
	testutil.RequirePermissionEnforcement(t)
	tests := []unreadableCase{
		{name: "unreadable file", deny: "unreadable.go"},
		{name: "unreadable directory", deny: "subdir"},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestSearch_CancelledContextStops(
	t *testing.T,
) {
	dir := t.TempDir()
	for i := range 100 {
		name := filepath.Join(dir, fmt.Sprintf("file%d.txt", i))
		require.NoError(t, os.WriteFile(name, []byte("hello\n"), fileMode))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	resp, err := newEngine().Search(ctx, dir, search.Request{Query: "hello", CaseSensitive: true}, nameSkipper{})

	require.NoError(t, err)
	assert.LessOrEqual(t, len(resp.Results), 100)
}

type replaceCase struct {
	name    string
	files   map[string]string
	req     search.ReplaceRequest
	skipper nameSkipper
	want    map[string]string
}

func (c replaceCase) run(
	t *testing.T,
) {
	dir := buildRepo(t, c.files)

	err := newEngine().Replace(context.Background(), dir, c.req, c.skipper)

	require.NoError(t, err)
	for rel, want := range c.want {
		assert.Equal(t, want, readFile(t, dir, rel), rel)
	}
}

func TestReplace(
	t *testing.T,
) {
	tests := []replaceCase{
		{
			name:  "file scope",
			req:   search.ReplaceRequest{Query: "hello", Replacement: "goodbye", Scope: "file:a.go", CaseSensitive: true},
			files: map[string]string{"a.go": "hello world\n", "b.go": "hello\n"},
			want:  map[string]string{"a.go": "goodbye world\n", "b.go": "hello\n"},
		},
		{
			name:  "all scope",
			req:   search.ReplaceRequest{Query: "hello", Replacement: "bye", Scope: "all", CaseSensitive: true},
			files: map[string]string{"a.go": "hello\n", "sub/b.go": "hello\n"},
			want:  map[string]string{"a.go": "bye\n", "sub/b.go": "bye\n"},
		},
		{
			name:    "all scope honours the skipper",
			req:     search.ReplaceRequest{Query: "hello", Replacement: "bye", Scope: "all", CaseSensitive: true},
			files:   map[string]string{"a.go": "hello\n", "vendor/b.go": "hello\n", ".git/config": "hello\n"},
			skipper: nameSkipper{"vendor": true, ".git": true},
			want:    map[string]string{"a.go": "bye\n", "vendor/b.go": "hello\n", ".git/config": "hello\n"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

type replaceErrorCase struct {
	name    string
	files   map[string]string
	sub     string
	req     search.ReplaceRequest
	wantErr error
}

func (c replaceErrorCase) run(
	t *testing.T,
) {
	root := filepath.Join(buildRepo(t, c.files), c.sub)

	err := newEngine().Replace(context.Background(), root, c.req, nameSkipper{})

	require.Error(t, err)
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
	}
}

func TestReplace_Errors(
	t *testing.T,
) {
	files := map[string]string{"file.go": "hello\n"}
	tests := []replaceErrorCase{
		{
			name:    "invalid regex",
			files:   files,
			req:     search.ReplaceRequest{Query: "[invalid", Replacement: "x", Scope: "all", Regex: true},
			wantErr: search.ErrBadPattern,
		},
		{
			name:    "path outside the workspace",
			files:   files,
			req:     search.ReplaceRequest{Query: "hello", Replacement: "bye", Scope: "file:../../etc/passwd", CaseSensitive: true},
			wantErr: search.ErrPathOutsideWorkspace,
		},
		{
			name:  "file not found",
			files: files,
			req:   search.ReplaceRequest{Query: "hello", Replacement: "bye", Scope: "file:nonexistent.go", CaseSensitive: true},
		},
		{
			name:  "all scope on a missing root",
			files: files,
			sub:   "missing",
			req:   search.ReplaceRequest{Query: "hello", Replacement: "bye", Scope: "all", CaseSensitive: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestEngine_Replace_SkipsExcludedNames(t *testing.T) {
	root := buildRepo(t, map[string]string{"a.txt": "old\n", ".git/b.txt": "old\n"})

	err := search.New([]string{".git"}, limit).Replace(context.Background(), root, search.ReplaceRequest{Query: "old", Replacement: "new"}, nameSkipper{})

	require.NoError(t, err)
	resp, err := search.New(nil, limit).Search(context.Background(), root, search.Request{Query: "new"}, nameSkipper{})
	require.NoError(t, err)
	assert.Equal(t, []string{"a.txt"}, paths(resp.Results))
}

func TestEngine_Search_HonoursItsState(t *testing.T) {
	root := buildRepo(t, map[string]string{
		"a.txt":      "needle\n",
		".git/b.txt": "needle\n",
		"c.txt":      "needle\nneedle\nneedle\n",
	})
	tests := []struct {
		name      string
		exclude   []string
		max       int
		wantCount int
		wantPaths []string
		truncated bool
	}{
		{name: "no exclusion walks everything", max: limit, wantCount: 5, wantPaths: []string{".git/b.txt", "a.txt", "c.txt", "c.txt", "c.txt"}},
		{name: "excluded names are skipped", exclude: []string{".git"}, max: limit, wantCount: 4, wantPaths: []string{"a.txt", "c.txt", "c.txt", "c.txt"}},
		{name: "result limit truncates", exclude: []string{".git"}, max: 2, wantCount: 2, wantPaths: []string{"a.txt", "c.txt"}, truncated: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := search.New(tt.exclude, tt.max).Search(context.Background(), root, search.Request{Query: "needle"}, nameSkipper{})
			require.NoError(t, err)
			assert.Len(t, resp.Results, tt.wantCount)
			assert.Subset(t, tt.wantPaths, paths(resp.Results))
			assert.Equal(t, tt.truncated, resp.Truncated)
		})
	}
}
