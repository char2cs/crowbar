package extkit_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

type panelArchive struct {
	Contributes map[string]yaml.Node `yaml:"contributes"`
	Files       map[string]string    `yaml:"files"`
}

func TestBuildPanelDeclaresSurfacesAndBundle(t *testing.T) {
	recorded := &recordedRun{output: writeRustOutput}
	path, err := extkit.NewHarnessBuilder(recorded.run).Build(
		context.Background(), filepath.Join("testdata", extkit.PanelID), t.TempDir())
	require.NoError(t, err)
	entries := readArchive(t, path)
	var manifest panelArchive
	require.NoError(t, yaml.Unmarshal([]byte(entries["crowbar.extension.yaml"]), &manifest))
	for _, file := range []string{"extension.wasm", "ui/index.html", "ui/panel.js"} {
		require.Contains(t, manifest.Files, file)
		require.Contains(t, entries, file)
	}
	require.Contains(t, entries["ui/panel.js"], `from "@crowbar/pane-sdk"`)
	require.Contains(t, entries["ui/panel.js"], extkit.PanelPingAction)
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
			node := manifest.Contributes[tc.surface]
			var items []map[string]any
			require.NoError(t, node.Decode(&items))
			require.Len(t, items, 1)
			require.Equal(t, tc.id, items[0]["id"])
			require.Equal(t, tc.entry, items[0]["entry"])
		})
	}
}

func TestPagePing(t *testing.T) {
	ctx, session := openSession(t)
	value, err := session.PagePing(ctx)
	require.NoError(t, err)
	require.Equal(t, "did-"+extkit.PanelPingAction, value)
}
