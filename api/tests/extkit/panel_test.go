package extkit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

type panelArchive struct {
	Contributes map[string][]map[string]any `yaml:"contributes"`
	Files       map[string]string           `yaml:"files"`
}

func TestPackPanelDeclaresSurfacesAndBundle(t *testing.T) {
	path, err := extkit.PackPanel(filepath.Join("testdata", "panel"), t.TempDir())
	require.NoError(t, err)
	entries := readArchive(t, path)
	var manifest panelArchive
	require.NoError(t, yaml.Unmarshal([]byte(entries["crowbar.extension.yaml"]), &manifest))
	require.Contains(t, manifest.Files, "ui/index.html")
	require.NotEmpty(t, entries["ui/index.html"])
	tests := []struct {
		surface string
		id      string
		entry   string
	}{
		{surface: "sidebars", id: "notes", entry: "ui/index.html#notes"},
		{surface: "ide-tabs", id: "tab", entry: "ui/index.html#tab"},
		{surface: "modals", id: "confirm", entry: "ui/index.html#confirm"},
	}
	for _, tc := range tests {
		t.Run(tc.surface, func(t *testing.T) {
			items := manifest.Contributes[tc.surface]
			require.Len(t, items, 1)
			require.Equal(t, tc.id, items[0]["id"])
			require.Equal(t, tc.entry, items[0]["entry"])
		})
	}
}

func TestPackPanelRefusesMissingBundle(t *testing.T) {
	source := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(source, "crowbar.extension.yaml"),
		[]byte("id: panel\nversion: 1.0.0\n"), 0o600))
	_, err := extkit.PackPanel(source, t.TempDir())
	require.ErrorIs(t, err, os.ErrNotExist)
}
