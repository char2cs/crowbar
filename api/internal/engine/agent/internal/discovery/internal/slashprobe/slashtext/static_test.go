package slashtext_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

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

func staticSpec() *descriptor.SlashCatalogSpec {
	spec := textSectionSpec()
	spec.Builtins = []descriptor.CatalogBuiltin{
		{Name: "compact", Description: "Free up context"},
		{Name: "status", Description: "Show status", Terminal: true},
	}
	spec.Workspace = []descriptor.CatalogWorkspaceDir{
		{Dir: ".claude/commands", Source: "project"},
		{Dir: ".claude/skills", Entry: "SKILL.md", Source: "project"},
	}
	return spec
}

func terminalOf(
	t *testing.T,
	cat slash.Catalog,
	label string,
) bool {
	t.Helper()
	for _, item := range cat.Items {
		if item.Label == label {
			return item.Terminal
		}
	}
	require.FailNow(t, "no item labelled "+label)
	return false
}

func TestSlashStatic_Probe_ListsBuiltinsAndWorkspaceCommandsAndSkills(t *testing.T) {
	cwd := t.TempDir()
	writeWorkspaceFiles(t, cwd, map[string]string{
		".claude/commands/review.md":     "---\nname: review\ndescription: Review code\n---\nbody",
		".claude/commands/plain.md":      "# Plain thing\nbody",
		".claude/commands/notes.txt":     "ignored",
		".claude/skills/deploy/SKILL.md": "# Ship it\nbody",
		".claude/skills/empty/README.md": "not an entry",
	})

	got, err := slashProbeIn(t, cwd, descriptorWith(staticSpec()), &scriptedExecutor{})

	require.NoError(t, err)
	assert.Equal(t, []string{"/compact", "/status"}, labelsOfKind(got, slash.CatalogItemKindBuiltin))
	assert.Equal(t, []string{"/plain", "/review"}, labelsOfKind(got, slash.CatalogItemKindCommand))
	assert.Equal(t, []string{"/deploy"}, labelsOfKind(got, slash.CatalogItemKindSkill))
	assert.True(t, terminalOf(t, got, "/status"), "a terminal builtin must say so")
	assert.False(t, terminalOf(t, got, "/compact"))
}

func TestSlashStatic_Probe_AMissingWorkspaceDirectoryContributesNothing(t *testing.T) {
	got, err := slashProbeIn(t, t.TempDir(), descriptorWith(staticSpec()), &scriptedExecutor{})

	require.NoError(t, err)
	assert.Equal(t, []string{"/compact", "/status"}, labelsOfKind(got, slash.CatalogItemKindBuiltin))
	assert.Empty(t, labelsOfKind(got, slash.CatalogItemKindCommand))
}
