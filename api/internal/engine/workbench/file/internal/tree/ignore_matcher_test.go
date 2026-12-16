package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

func TestIgnoreMatcherMatch(t *testing.T) {
	gitKeep := []string{"*", "!/.git/", "!/.git/**"}
	cases := []struct {
		name    string
		sources []tree.IgnoreSource
		path    string
		isDir   bool
		want    bool
	}{
		{"no sources ordinary path", nil, "/repo/src/main.go", false, false},
		{"no sources default name", nil, "/repo/.git", true, true},
		{"no sources default name below", nil, "/repo/.git/HEAD", false, true},
		{"no sources default name deep", nil, "/repo/a/b/.svn/x", false, true},
		{"no sources ds store", nil, "/repo/a/.DS_Store", false, true},
		{"no sources cvs", nil, "/repo/CVS/Root", false, true},
		{"no sources hg", nil, "/repo/.hg", true, true},
		{"similar name not excluded", nil, "/repo/.github/ci.yml", false, false},
		{
			"git list keeps HEAD visible",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"!/.git/", "!/.git/**"}}},
			"/repo/.git/HEAD", false, false,
		},
		{
			"git list keeps refs visible",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"!/.git/", "!/.git/**"}}},
			"/repo/.git/refs/heads/main", false, false,
		},
		{
			"git list keeps .git dir visible",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"!/.git/", "!/.git/**"}}},
			"/repo/.git", true, false,
		},
		{
			"git list still excludes nested .git",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"!/.git/", "!/.git/**"}}},
			"/repo/sub/.git/HEAD", false, true,
		},
		{
			"catch-all with git list keeps HEAD",
			[]tree.IgnoreSource{{Base: "/repo", Lines: gitKeep}},
			"/repo/.git/HEAD", false, false,
		},
		{
			"catch-all with git list ignores source",
			[]tree.IgnoreSource{{Base: "/repo", Lines: gitKeep}},
			"/repo/src", true, true,
		},
		{
			"path under no base uses only default list",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"*.log"}}},
			"/other/app.log", false, false,
		},
		{
			"path under no base excludes default names",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"*.log"}}},
			"/other/.git/HEAD", false, true,
		},
		{
			"nested base applies below its directory",
			[]tree.IgnoreSource{{Base: "/repo/src", Lines: []string{"generated/"}}},
			"/repo/src/generated", true, true,
		},
		{
			"nested base does not apply above",
			[]tree.IgnoreSource{{Base: "/repo/src", Lines: []string{"generated/"}}},
			"/repo/generated", true, false,
		},
		{
			"nearest base wins over outer",
			[]tree.IgnoreSource{
				{Base: "/repo/src", Lines: []string{"!*.log"}},
				{Base: "/repo", Lines: []string{"*.log"}},
			},
			"/repo/src/app.log", false, false,
		},
		{
			"outer base still applies outside nearest",
			[]tree.IgnoreSource{
				{Base: "/repo/src", Lines: []string{"!*.log"}},
				{Base: "/repo", Lines: []string{"*.log"}},
			},
			"/repo/docs/app.log", false, true,
		},
		{
			"same base keeps order",
			[]tree.IgnoreSource{
				{Base: "/repo", Lines: []string{"*.log"}},
				{Base: "/repo", Lines: []string{"!app.log"}},
			},
			"/repo/app.log", false, false,
		},
		{
			"trailing separator on base",
			[]tree.IgnoreSource{{Base: "/repo/", Lines: []string{"*.log"}}},
			"/repo/app.log", false, true,
		},
		{
			"unclean path",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"*.log"}}},
			"/repo/src/../app.log", false, true,
		},
		{
			"sibling with shared prefix is outside base",
			[]tree.IgnoreSource{{Base: "/repo", Lines: []string{"*.log"}}},
			"/repo2/app.log", false, false,
		},
		{"root path", nil, "/", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := tree.NewIgnoreMatcher(tc.sources)

			assert.Equal(t, tc.want, probe{path: tc.path, isDir: tc.isDir}.against(m))
		})
	}
}

func TestNewIgnoreMatcher_WithoutSourcesKeepsTheDefaultExcludes(t *testing.T) {
	cases := []struct {
		name  string
		path  string
		isDir bool
		want  bool
	}{
		{"ordinary file", "/repo/src/main.go", false, false},
		{"git dir", "/repo/.git", true, true},
		{"file under svn", "/repo/.svn/entries", false, true},
		{"ds store", "/repo/.DS_Store", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, probe{path: tc.path, isDir: tc.isDir}.against(tree.NewIgnoreMatcher(nil)))
		})
	}
}

type probe struct {
	path  string
	isDir bool
}

func (p probe) against(
	m *tree.IgnoreMatcher,
) bool {
	if p.isDir {
		return m.MatchDir(p.path)
	}
	return m.MatchFile(p.path)
}
