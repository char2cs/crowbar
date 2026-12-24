package registry_test

import (
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestLoadScenarios(t *testing.T) {
	tests := []struct {
		name    string
		files   fstest.MapFS
		wantIDs []kind.ID
		wantErr error
	}{
		{name: "empty tree", files: fstest.MapFS{}},
		{name: "two areas", files: scenarioFS("UF-THR-03", "UF-GIT-05"), wantIDs: []kind.ID{"UF-GIT-05", "UF-THR-03"}},
		{
			name:    "file in the wrong area",
			files:   fstest.MapFS{"GIT/UF-THR-03.yaml": &fstest.MapFile{Data: []byte(scenarioSource("UF-THR-03", "api", "steady"))}},
			wantErr: scenario.ErrPathMismatch,
		},
		{
			name:    "invalid scenario",
			files:   fstest.MapFS{"THR/UF-THR-03.yaml": &fstest.MapFile{Data: []byte("id: UF-THR-03\n")}},
			wantErr: scenario.ErrEmptySection,
		},
		{name: "testdata holds fixtures, never scenarios", files: fstest.MapFS{"testdata/mcp/in.yaml": &fstest.MapFile{Data: []byte("not: a scenario")}}},
		{name: "other files are ignored", files: fstest.MapFS{"THR/notes.txt": &fstest.MapFile{Data: []byte("x")}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loaded, err := registry.LoadScenarios(tc.files)
			require.ErrorIs(t, err, tc.wantErr)
			require.ElementsMatch(t, tc.wantIDs, idsOf(loaded))
		})
	}
}

func idsOf(loaded registry.Scenarios) (ids []kind.ID) {
	for id := range loaded {
		ids = append(ids, id)
	}
	return ids
}

func TestLoadScenariosKeepsVersionOverrides(t *testing.T) {
	source := `id: UF-THR-03
surfaces: [api]
variants: [steady]
when:
  - post: {action: thread.create, expect: {status: 200}}
    versions: {v0: {expect: {status: 201}}}
then:
  - stream: turn.finished
`
	loaded, err := registry.LoadScenarios(fstest.MapFS{"THR/UF-THR-03.yaml": &fstest.MapFile{Data: []byte(source)}})
	require.NoError(t, err)
	resolved := loaded["UF-THR-03"].ForVariant(condition.VariantSteady, daemon.V0)
	require.Equal(t, 201, resolved.When[0].Post.Expect["status"])
}

func TestShippedScenariosCheckEverySurfaceTheyList(t *testing.T) {
	loaded, err := registry.LoadScenarios(os.DirFS("../scenarios"))
	require.NoError(t, err)
	for id, declared := range loaded {
		unchecked := slices.DeleteFunc(slices.Clone(declared.Surfaces), declared.ChecksOn)
		assert.Empty(t, unchecked, id)
	}
}
