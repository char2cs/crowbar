package capture_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type commandMetaCase struct {
	name      string
	body      string
	wantLabel string
	wantDesc  string
}

func runCommandMetaCase(
	t *testing.T,
	tc commandMetaCase,
) {
	t.Helper()
	cwd := t.TempDir()
	writeWorkspaceFiles(t, cwd, map[string]string{".claude/commands/stem.md": tc.body})
	spec := textSectionSpec()
	spec.Workspace = []descriptor.CatalogWorkspaceDir{{Dir: ".claude/commands", Source: "project"}}

	got, err := slashProbeIn(t, cwd, descriptorWith(spec), &scriptedExecutor{})

	require.NoError(t, err)
	commands := labelsOfKind(got, slash.CatalogItemKindCommand)
	assert.Equal(t, []string{tc.wantLabel}, commands)
	assert.Equal(t, tc.wantDesc, descriptionOfKind(got, slash.CatalogItemKindCommand))
}

func descriptionOfKind(
	cat slash.Catalog,
	kind string,
) (
	description string,
) {
	for _, item := range cat.Items {
		if item.Kind == kind {
			return item.Description
		}
	}
	return ""
}

func TestSlashCommandMeta_Probe_ReadsFrontMatterFields(t *testing.T) {
	tests := []commandMetaCase{
		{
			name:      "quoted name and description are unquoted",
			body:      "---\nname: 'quoted'\ndescription: \"double\"\n---\nbody",
			wantLabel: "/quoted",
			wantDesc:  "double",
		},
		{
			name:      "a missing name falls back to the file stem",
			body:      "---\ndescription: only\n---\nbody",
			wantLabel: "/stem",
			wantDesc:  "only",
		},
		{
			name:      "a file without front matter takes its first line as the description",
			body:      "## Heading text\nbody",
			wantLabel: "/stem",
			wantDesc:  "Heading text",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runCommandMetaCase(t, tc)
		})
	}
}

func writeWorkspaceFiles(
	t *testing.T,
	root string,
	files map[string]string,
) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}
}
