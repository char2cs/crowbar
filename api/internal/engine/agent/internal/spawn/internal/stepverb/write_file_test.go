package stepverb_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFileStep(
	args map[string]any,
) runstep.Step {
	return runstep.Step{Verb: "write_file", Args: args}
}

func TestWriteFile_Materialises(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "src.json")
	require.NoError(t, os.WriteFile(existing, []byte("original"), 0o600))
	tests := []struct {
		name string
		args func(dir string) map[string]any
		want string
	}{
		{
			name: "content under nested directories",
			args: func(dir string) map[string]any {
				return map[string]any{"path": filepath.Join(dir, "nested", "out.json"), "content": `{"seg":"{segid}"}`}
			},
			want: `{"seg":"SEG"}`,
		},
		{
			name: "copy of an existing source",
			args: func(dir string) map[string]any {
				return map[string]any{"path": filepath.Join(dir, "nested", "out.json"), "from": existing}
			},
			want: "original",
		},
		{
			name: "empty file for a missing source",
			args: func(dir string) map[string]any {
				return map[string]any{"path": filepath.Join(dir, "nested", "out.json"), "from": filepath.Join(dir, "gone")}
			},
			want: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			args := tc.args(dir)

			err := spawnplan.Inject(probe(t, ""), template.Values{Segid: "SEG"}, &spawn.Plan{}, []runstep.Step{writeFileStep(args)})

			require.NoError(t, err)
			body, err := os.ReadFile(filepath.Join(dir, "nested", "out.json"))
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(body))
		})
	}
}

func TestWriteFile_ExpandsATildeSourceAgainstTheHomeDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.WriteFile(filepath.Join(home, "settings.json"), []byte("from home"), 0o600))
	destination := filepath.Join(t.TempDir(), "out.json")

	err := spawnplan.Inject(probe(t, ""), template.Values{}, &spawn.Plan{}, []runstep.Step{
		writeFileStep(map[string]any{"path": destination, "from": "~/settings.json"}),
	})

	require.NoError(t, err)
	body, err := os.ReadFile(destination)
	require.NoError(t, err)
	assert.Equal(t, "from home", string(body))
}

func TestWriteFile_Failures(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	sourceDir := filepath.Join(dir, "adir")
	require.NoError(t, os.Mkdir(sourceDir, 0o750))
	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{
			name: "parent is a file",
			args: map[string]any{"path": filepath.Join(blocker, "x"), "content": "c"},
			want: "mkdir",
		},
		{
			name: "source is a directory",
			args: map[string]any{"path": filepath.Join(dir, "dst"), "from": sourceDir},
			want: "agents: copy:",
		},
		{
			name: "destination is a directory",
			args: map[string]any{"path": sourceDir, "from": blocker},
			want: "copy create",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := spawnplan.Inject(probe(t, ""), template.Values{}, &spawn.Plan{}, []runstep.Step{writeFileStep(tc.args)})

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}
