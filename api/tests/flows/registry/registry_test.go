package registry_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const validRegistry = `flows:
  - id: UF-THR-03
    area: THR
    destination: Engine
  - id: UF-GIT-05
    area: GIT
    destination: git ext
  - id: UF-THR-24
    area: THR
    destination: retired
    retired: removed by the maintainer
`

func scenarioSource(
	id string,
	surfaces string,
	variants string,
) string {
	return fmt.Sprintf(`id: %s
surfaces: [%s]
variants: [%s]
when:
  - get: {action: thread.get}
then:
  - stream: turn.finished
`, id, surfaces, variants)
}

func scenarioFS(ids ...string) (files fstest.MapFS) {
	files = fstest.MapFS{}
	for _, id := range ids {
		area := strings.Split(id, "-")[1]
		files[area+"/"+id+".yaml"] = &fstest.MapFile{Data: []byte(scenarioSource(id, "api", "steady"))}
	}
	return files
}

func loadRegistry(t *testing.T) (loaded registry.Registry) {
	t.Helper()
	files := fstest.MapFS{"flows.yaml": &fstest.MapFile{Data: []byte(validRegistry)}}
	loaded, err := registry.Load(files, "flows.yaml")
	require.NoError(t, err)
	return loaded
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "valid", source: validRegistry},
		{name: "duplicate id", source: validRegistry + "  - id: UF-THR-03\n    area: THR\n    destination: shell\n", wantErr: registry.ErrDuplicateID},
		{name: "retired without reason", source: "flows:\n  - id: UF-GIT-04\n    area: GIT\n    destination: dead\n", wantErr: entry.ErrRetiredWithoutReason},
		{name: "unknown destination", source: "flows:\n  - id: UF-GIT-04\n    area: GIT\n    destination: mobile\n", wantErr: entry.ErrUnknownDestination},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"flows.yaml": &fstest.MapFile{Data: []byte(tc.source)}}
			_, err := registry.Load(files, "flows.yaml")
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestLoadRejectsMalformedFiles(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "unknown field", source: "flows:\n  - id: UF-THR-03\n    area: THR\n    destination: Engine\n    note: x\n"},
		{name: "not yaml", source: "flows: ["},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"flows.yaml": &fstest.MapFile{Data: []byte(tc.source)}}
			_, err := registry.Load(files, "flows.yaml")
			require.Error(t, err)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := registry.Load(fstest.MapFS{}, "flows.yaml")
	require.Error(t, err)
}

func TestFindAndLive(t *testing.T) {
	loaded := loadRegistry(t)
	flow, found := loaded.Find("UF-GIT-05")
	require.True(t, found)
	require.Equal(t, entry.DestinationGit, flow.Destination)
	_, found = loaded.Find("UF-THR-99")
	require.False(t, found)
	require.Len(t, loaded.Live(), 2)
}

func TestShippedRegistry(t *testing.T) {
	loaded, err := registry.Load(os.DirFS(".."), "flows.yaml")
	require.NoError(t, err)
	retired := []kind.ID{
		"UF-CMP-08", "UF-ONB-02", "UF-GIT-04", "UF-GIT-06", "UF-GIT-07", "UF-GIT-08", "UF-GIT-09",
		"UF-GIT-11", "UF-GIT-12", "UF-GIT-16", "UF-THR-24", "UF-THR-26", "UF-THR-27",
	}
	wantAreas := map[string]int{
		"ONB": 9, "SPC": 7, "TRE": 13, "THR": 27, "PRV": 13, "CMP": 9, "TOL": 9, "GIT": 20,
		"REV": 7, "WRK": 19, "SET": 6, "HST": 5, "LIF": 8, "NTF": 2, "WIN": 5, "CLI": 4, "EXT": 9, "APR": 1, "VER": 3,
	}
	gotAreas := map[string]int{}
	for _, entry := range loaded.Flows {
		gotAreas[entry.Area]++
	}
	require.Len(t, loaded.Flows, 176)
	require.Equal(t, wantAreas, gotAreas)
	require.Len(t, loaded.Live(), 163)
	for _, id := range retired {
		entry, found := loaded.Find(id)
		require.True(t, found, id)
		require.True(t, entry.Destination.IsRetired(), id)
		require.NotEmpty(t, entry.Retired, id)
	}
}

func TestShippedQuarantine(t *testing.T) {
	held, err := registry.LoadQuarantine(os.DirFS(".."), "quarantine.yaml")
	require.NoError(t, err)
	require.Empty(t, held.Holds)
}
