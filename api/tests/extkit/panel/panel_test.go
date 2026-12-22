package panel_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/panel"
)

type panelArchive struct {
	Contributes map[string]yaml.Node `yaml:"contributes"`
	Files       map[string]string    `yaml:"files"`
}

func TestBuildPanelDeclaresSurfacesAndBundle(t *testing.T) {
	recorded := &fixture.RecordedRun{Output: fixture.WriteRustOutput}
	path, err := build.New(recorded.Run).Build(
		context.Background(), filepath.Join("..", "testdata", panel.PanelID), t.TempDir())
	require.NoError(t, err)
	entries := fixture.ReadArchive(t, path)
	var spec panelArchive
	require.NoError(t, yaml.Unmarshal([]byte(entries["crowbar.extension.yaml"]), &spec))
	for _, file := range []string{"extension.wasm", "ui/index.html", "ui/panel.js"} {
		require.Contains(t, spec.Files, file)
		require.Contains(t, entries, file)
	}
	require.Contains(t, entries["ui/panel.js"], `from "@crowbar/pane-sdk"`)
	require.Contains(t, entries["ui/panel.js"], panel.PanelPingAction)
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
			node := spec.Contributes[tc.surface]
			var items []map[string]any
			require.NoError(t, node.Decode(&items))
			require.Len(t, items, 1)
			require.Equal(t, tc.id, items[0]["id"])
			require.Equal(t, tc.entry, items[0]["entry"])
		})
	}
}

func TestPagePing(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	value, err := panel.PagePing(ctx, sess)
	require.NoError(t, err)
	require.Equal(t, "did-"+panel.PanelPingAction, value)
}
