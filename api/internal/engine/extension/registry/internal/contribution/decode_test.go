package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type testDecodeCase struct {
	name    string
	raw     []byte
	wantErr bool
}

func TestDecode(t *testing.T) {
	tests := []testDecodeCase{
		{"git manifest", manifestWith(t), false},
		{"bad manifest", []byte("manifest: 1\n"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDecodeCase) run(
	t *testing.T,
) {
	spec, err := contribution.Decode(tt.raw)

	if tt.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, "git", spec.ID)
	assert.Equal(t, "1.0.0", spec.Version)
	assert.Equal(t, "extension.wasm", spec.Wasm)
	assert.Len(t, spec.Files, 12)
}
