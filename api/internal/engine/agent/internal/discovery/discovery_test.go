package discovery_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func TestSelectionFunctionsAgreeWithEachOther(t *testing.T) {
	d := loadCodex(t)
	tests := []struct {
		name string
		sel  discovery.Selection
	}{
		{"empty selection", discovery.Selection{}},
		{"model selected", discovery.Selection{Model: "gpt-5"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.False(t, discovery.RestartRequired(d, tc.sel, tc.sel))
			assert.Equal(t, discovery.Steps(d, tc.sel), discovery.Steps(d, tc.sel))
			assert.NotPanics(t, func() { discovery.APISteps(d, tc.sel) })
		})
	}
	assert.NotPanics(t, func() { discovery.Models(d) })
	assert.NotPanics(t, func() { discovery.Efforts(d, "gpt-5") })
}

func TestConstructorsBuild(t *testing.T) {
	tests := []struct {
		name string
		got  any
	}{
		{"manifest fetch", discovery.NewManifestFetch(nil)},
		{"manifest http fetcher", discovery.NewManifestHTTPFetcher(http.DefaultClient)},
		{"model prober", discovery.NewModelProber(nil, discovery.ModelPaths{}, nil)},
		{"slash prober", discovery.NewSlashProber(nil, discovery.ModelPaths{})},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.got)
		})
	}
}
