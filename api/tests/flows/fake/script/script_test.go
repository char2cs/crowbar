package script_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const rigScenarios = "../../../../../tools/docker/novnc-shell/agent/scenarios"

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantKinds []script.Kind
		wantErr   error
	}{
		{
			name:      "six behaviours",
			source:    "steps:\n- {do: hang}\n- {do: exit, code: 9}\n- {do: garbage, event: tool_post}\n- {do: ask, message: ok}\n- {do: subagent, id: a}\n- {do: compact, hold: true}\n",
			wantKinds: []script.Kind{script.KindHang, script.KindExit, script.KindGarbage, script.KindAsk, script.KindSubagent, script.KindCompact},
		},
		{name: "description", source: "description: d\nsteps: [{do: hang}]\n", wantKinds: []script.Kind{script.KindHang}},
		{name: "empty", source: "steps: []\n", wantErr: script.ErrEmptyScript},
		{name: "unknown kind", source: "steps: [{do: dance}]\n", wantErr: script.ErrUnknownKind},
		{name: "invalid step", source: "steps: [{do: text}]\n", wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := script.Parse([]byte(tc.source))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantKinds, kindsOf(parsed))
		})
	}
}

func TestParseComposer(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   *script.Composer
	}{
		{name: "absent", source: "steps: [{do: hang}]\n"},
		{name: "empty box", source: "composer: {}\nsteps: [{do: hang}]\n", want: &script.Composer{}},
		{
			name:   "draft behind the cursor",
			source: "composer: {draft: half, caret_home: true}\nsteps: [{do: hang}]\n",
			want:   &script.Composer{Draft: "half", CaretHome: true},
		},
		{name: "faint suggestion", source: "composer: {ghost: run the tests}\nsteps: [{do: hang}]\n", want: &script.Composer{Ghost: "run the tests"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := script.Parse([]byte(tc.source))
			require.NoError(t, err)
			require.Equal(t, tc.want, parsed.Composer)
		})
	}
}

func kindsOf(
	parsed script.Script,
) (
	kinds []script.Kind,
) {
	for _, step := range parsed.Steps {
		kinds = append(kinds, step.Kind)
	}
	return kinds
}

func TestParseRejectsUnknownKey(t *testing.T) {
	_, err := script.Parse([]byte("plot: x\nsteps: [{do: hang}]\n"))
	require.Error(t, err)
}

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{"ok.yaml": {Data: []byte("steps: [{do: hang}]\n")}, "bad.yaml": {Data: []byte("steps: []\n")}}
	tests := []struct {
		name    string
		file    string
		wantErr error
	}{
		{name: "script", file: "ok.yaml"},
		{name: "invalid", file: "bad.yaml", wantErr: script.ErrEmptyScript},
		{name: "missing", file: "none.yaml", wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := script.Load(fsys, tc.file)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestParseRigScenarios(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(rigScenarios, "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			requireRigScenario(t, file)
		})
	}
}

func requireRigScenario(
	t *testing.T,
	file string,
) {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	parsed, err := script.Parse(data)
	require.NoError(t, err)
	require.NotEmpty(t, parsed.Description)
}
