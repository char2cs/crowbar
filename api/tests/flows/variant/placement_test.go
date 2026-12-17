package variant_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func fixturesWithSpace(
	t *testing.T,
) string {
	t.Helper()
	fixtures := t.TempDir()
	space := filepath.Join(fixtures, "spaces", "main")
	require.NoError(t, os.MkdirAll(space, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(space, "notes.txt"), []byte("n"), 0o600))
	return fixtures
}

func TestPlaceRootPrecedence(t *testing.T) {
	fixtures := fixturesWithSpace(t)
	tests := []struct {
		name        string
		declared    []scenario.Fixture
		root        func(workdir string) string
		provider    string
		descriptors []string
	}{
		{name: "nothing declared", root: func(workdir string) string { return workdir }},
		{name: "space", declared: []scenario.Fixture{{Space: "main"}}, root: func(workdir string) string { return filepath.Join(workdir, "spaces", "main") }},
		{name: "repo", declared: []scenario.Fixture{{Repo: &scenario.RepoFixture{Commits: 2, Origin: true}}}, root: func(workdir string) string { return filepath.Join(workdir, "repos", "repo") }},
		{
			name:     "space wins over repo and provider is located",
			declared: []scenario.Fixture{{Repo: &scenario.RepoFixture{Commits: 1}}, {Space: "main"}, {Provider: "scripted"}},
			root:     func(workdir string) string { return filepath.Join(workdir, "spaces", "main") },
			provider: filepath.Join(fixtures, "providers", "scripted.yaml"),
		},
		{
			name:        "descriptor is located",
			declared:    []scenario.Fixture{{Descriptor: "acme"}},
			root:        func(workdir string) string { return workdir },
			descriptors: []string{filepath.Join(fixtures, "descriptors", "acme.yaml")},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			workdir := t.TempDir()
			placement, err := variant.Place(context.Background(), fixtures, workdir, tc.declared)
			require.NoError(t, err)
			require.Equal(t, tc.root(workdir), placement.Root())
			require.Equal(t, tc.provider, placement.Provider)
			require.Equal(t, tc.descriptors, placement.Descriptors)
			_, statErr := os.Stat(placement.Root())
			require.NoError(t, statErr)
		})
	}
}

func TestPlaceCopiesTheSpaceFixture(t *testing.T) {
	workdir := t.TempDir()
	placement, err := variant.Place(context.Background(), fixturesWithSpace(t), workdir, []scenario.Fixture{{Space: "main"}})
	require.NoError(t, err)
	body, err := os.ReadFile(filepath.Join(placement.Root(), "notes.txt"))
	require.NoError(t, err)
	require.Equal(t, "n", string(body))
}

func TestPlaceFailures(t *testing.T) {
	tests := []struct {
		name     string
		declared scenario.Fixture
	}{
		{name: "unknown space", declared: scenario.Fixture{Space: "absent"}},
		{name: "origin without commits", declared: scenario.Fixture{Repo: &scenario.RepoFixture{Origin: true}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := variant.Place(context.Background(), fixturesWithSpace(t), t.TempDir(), []scenario.Fixture{tc.declared})
			require.Error(t, err)
		})
	}
}

func TestPlaceSeveralSpacesAndRepos(t *testing.T) {
	fixtures := fixturesWithSpace(t)
	require.NoError(t, os.MkdirAll(filepath.Join(fixtures, "spaces", "other"), 0o700))
	workdir := t.TempDir()
	declared := []scenario.Fixture{
		{Space: "main"},
		{Space: "other"},
		{Repo: &scenario.RepoFixture{Name: "one", Commits: 1}},
		{Repo: &scenario.RepoFixture{Name: "two", Commits: 2, Origin: true}},
	}
	placement, err := variant.Place(context.Background(), fixtures, workdir, declared)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"main": filepath.Join(workdir, "spaces", "main"), "other": filepath.Join(workdir, "spaces", "other")}, placement.Spaces)
	require.Equal(t, map[string]string{"one": filepath.Join(workdir, "repos", "one", "repo"), "two": filepath.Join(workdir, "repos", "two", "repo")}, placement.Repos)
	require.Equal(t, placement.Spaces["main"], placement.Root())
	require.Equal(t, placement.Repos["one"], placement.Repo)
}
