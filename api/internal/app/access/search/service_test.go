package search_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	access "github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	"github.com/char2cs/crowbar/api/internal/app/model/searchview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

const (
	threadID = "t1"
	owner    = "git"
	folder   = "wt"
	space    = "s1"
	fileMode = 0o600
	dirMode  = 0o755
)

type fakeFolders struct {
	place   folderplace.Place
	sources []ignore.Source
	err     error
}

func (f fakeFolders) Place(
	_ context.Context,
	_ string,
) (
	place folderplace.Place,
	err error,
) {
	return f.place, f.err
}

func (f fakeFolders) IgnoreSources(
	_ context.Context,
	_ string,
) (
	sources []ignore.Source,
	err error,
) {
	return f.sources, nil
}

type fakeConstraints struct {
	rules []ignore.Rule
	err   error
}

func (f fakeConstraints) Constraints(
	_ context.Context,
	extension string,
	folderKey string,
) (
	rules []ignore.Rule,
	err error,
) {
	if extension != owner || folderKey != folder {
		return nil, nil
	}
	return f.rules, f.err
}

type nameMatcher struct {
	names []string
}

func (m nameMatcher) MatchFile(
	absPath string,
) bool {
	return m.skips(absPath)
}

func (m nameMatcher) MatchDir(
	absPath string,
) bool {
	return m.skips(absPath)
}

func (m nameMatcher) skips(
	absPath string,
) bool {
	for _, name := range m.names {
		if filepath.Base(absPath) == name {
			return true
		}
	}
	return false
}

type recordingMatchers struct {
	bases *[]string
	names []string
}

func (m recordingMatchers) Build(
	sources []ignore.Source,
) ignore.Matcher {
	for _, source := range sources {
		*m.bases = append(*m.bases, source.Base)
	}
	return nameMatcher{names: m.names}
}

func tree(
	t *testing.T,
) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"a.txt":       "needle\n",
		"skip/b.txt":  "needle\n",
		".git/c.txt":  "needle\n",
		"keep/d.txt":  "needle\n",
		"keep/e.skip": "needle\n",
	}
	for rel, content := range files {
		abs := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(abs), dirMode))
		require.NoError(t, os.WriteFile(abs, []byte(content), fileMode))
	}
	return dir
}

func newAccess(
	folders fakeFolders,
	constraints fakeConstraints,
	names []string,
	bases *[]string,
) access.Access {
	return access.New(folders, constraints, recordingMatchers{bases: bases, names: names}, workbench.New(nil, 1000))
}

func found(
	hits []searchview.HitView,
) (paths []string) {
	for _, r := range hits {
		paths = append(paths, r.FilePath)
	}
	return paths
}

func read(
	t *testing.T,
	path string,
) string {
	t.Helper()
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(got)
}

func TestSearch_SkipsMatcherExclusions(
	t *testing.T,
) {
	tests := []struct {
		name  string
		names []string
		want  []string
	}{
		{"nothing excluded", nil, []string{".git/c.txt", "a.txt", "keep/d.txt", "keep/e.skip", "skip/b.txt"}},
		{"default and pushed names excluded", []string{".git", "skip", "e.skip"}, []string{"a.txt", "keep/d.txt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := tree(t)
			var bases []string
			acc := newAccess(fakeFolders{place: folderplace.Place{Root: root, Space: space}}, fakeConstraints{}, tc.names, &bases)

			result, err := acc.Search(context.Background(), threadID, searchview.RequestView{Query: "needle"})

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, found(result.Results))
		})
	}
}

func TestSearch_PassesOnlyRelatedOwnedFolderPatterns(
	t *testing.T,
) {
	root := filepath.Join(t.TempDir(), "project")
	require.NoError(t, os.MkdirAll(root, dirMode))
	sources := []ignore.Source{
		{Base: root, Lines: []string{"x"}},
		{Base: filepath.Join(root, "sub"), Lines: []string{"y"}},
		{Base: filepath.Dir(root), Lines: []string{"z"}},
		{Base: root + "-other", Lines: []string{"w"}},
	}
	var bases []string
	acc := newAccess(fakeFolders{place: folderplace.Place{Root: root, Space: space}, sources: sources}, fakeConstraints{}, nil, &bases)

	_, err := acc.Search(context.Background(), threadID, searchview.RequestView{Query: "needle"})

	require.NoError(t, err)
	assert.Equal(t, []string{root, filepath.Join(root, "sub"), filepath.Dir(root)}, bases)
}

func TestSearch_Failures(
	t *testing.T,
) {
	placeErr := errors.New("no thread")
	tests := []struct {
		name    string
		folders fakeFolders
		req     searchview.RequestView
		wantErr error
	}{
		{"thread cannot be placed", fakeFolders{err: placeErr}, searchview.RequestView{Query: "x"}, placeErr},
		{"bad pattern", fakeFolders{place: folderplace.Place{Root: t.TempDir()}}, searchview.RequestView{Query: "(", Regex: true}, workbench.ErrBadPattern},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var bases []string
			acc := newAccess(tc.folders, fakeConstraints{}, nil, &bases)

			_, err := acc.Search(context.Background(), threadID, tc.req)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

type replaceCase struct {
	name        string
	place       folderplace.Place
	constraints fakeConstraints
	wantErr     error
	wantContent string
	wantMessage string
}

func (c replaceCase) run(
	t *testing.T,
) {
	root := t.TempDir()
	target := filepath.Join(root, "a.txt")
	require.NoError(t, os.WriteFile(target, []byte("needle\n"), fileMode))
	place := c.place
	place.Root = root
	var bases []string
	acc := newAccess(fakeFolders{place: place}, c.constraints, nil, &bases)

	err := acc.Replace(context.Background(), threadID, searchview.ReplaceRequestView{Query: "needle", Replacement: "done", Scope: "file:a.txt"})

	require.ErrorIs(t, err, c.wantErr)
	assert.Equal(t, c.wantContent, read(t, target))
	if err != nil {
		assert.Contains(t, err.Error(), c.wantMessage)
	}
}

func TestReplace(
	t *testing.T,
) {
	denyWrite := ignore.Rule{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
	denyMove := ignore.Rule{On: "move", Effect: "deny", Reason: "pinned"}
	constraintErr := errors.New("store down")
	owned := folderplace.Place{Space: space, Owner: owner, FolderKey: folder}
	tests := []replaceCase{
		{"unowned thread replaces", folderplace.Place{Space: space}, fakeConstraints{rules: []ignore.Rule{denyWrite}}, nil, "done\n", ""},
		{"owned without rules replaces", owned, fakeConstraints{}, nil, "done\n", ""},
		{"move constraint does not refuse", owned, fakeConstraints{rules: []ignore.Rule{denyMove}}, nil, "done\n", ""},
		{"file-write deny refuses naming the extension", owned, fakeConstraints{rules: []ignore.Rule{denyMove, denyWrite}}, fileview.ErrRefused, "needle\n", "refused: git: Read-only: this branch is locked"},
		{"constraint lookup failure", owned, fakeConstraints{err: constraintErr}, constraintErr, "needle\n", "store down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestReplace_SkipsExcludedFilesInWholeScope(
	t *testing.T,
) {
	root := tree(t)
	var bases []string
	acc := newAccess(fakeFolders{place: folderplace.Place{Root: root, Space: space}}, fakeConstraints{}, []string{"skip", ".git"}, &bases)

	err := acc.Replace(context.Background(), threadID, searchview.ReplaceRequestView{Query: "needle", Replacement: "done"})

	require.NoError(t, err)
	assert.Equal(t, "done\n", read(t, filepath.Join(root, "a.txt")))
	assert.Equal(t, "needle\n", read(t, filepath.Join(root, "skip", "b.txt")))
	assert.Equal(t, "needle\n", read(t, filepath.Join(root, ".git", "c.txt")))
}
