package safepath_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

func TestLocate_MatchesByFileIdentity(t *testing.T) {
	parent := t.TempDir()
	wt := filepath.Join(parent, "wt")
	require.NoError(t, os.Mkdir(wt, 0o700))
	alias := filepath.Join(t.TempDir(), "alias")
	require.NoError(t, os.Symlink(wt, alias))
	roots := []string{parent, "", filepath.Join(parent, "gone"), wt, wt}

	hits, rel := safepath.Locate(filepath.Join(alias, "src", "a.md"), roots)
	assert.Equal(t, []int{3, 4}, hits)
	assert.Equal(t, filepath.Join("src", "a.md"), rel)

	hits, _ = safepath.Locate(filepath.Join(t.TempDir(), "a.md"), roots)
	assert.Empty(t, hits, "a path under no root is located nowhere")
}

func TestLocate_SpellsTheRestAsOnDisk(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "src"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "a.md"), nil, 0o600))
	shouted := filepath.Join(root, "SRC", "A.md")
	if _, err := os.Stat(shouted); err != nil {
		t.Skip("case-sensitive volume")
	}

	_, rel := safepath.Locate(shouted, []string{root})
	assert.Equal(t, filepath.Join("src", "a.md"), rel)
}

func TestLocate_SpellsNormalizationAsOnDisk(t *testing.T) {
	const nfc, nfd = "café.md", "café.md"
	cases := []struct {
		name   string
		onDisk string
		typed  string
	}{
		{name: "composed on disk", onDisk: nfc, typed: nfd},
		{name: "decomposed on disk", onDisk: nfd, typed: nfc},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertSpelledOnDisk(t, tc.onDisk, tc.typed)
		})
	}
}

func assertSpelledOnDisk(
	t *testing.T,
	onDisk string,
	typed string,
) {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, onDisk), nil, 0o600))
	if _, err := os.Stat(filepath.Join(root, typed)); err != nil {
		t.Skip("normalization-sensitive volume")
	}

	_, rel := safepath.Locate(filepath.Join(root, typed), []string{root})
	assert.Equal(t, onDisk, rel)
}
