package contribution_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type testDecodeCase struct {
	name    string
	raw     []byte
	wantErr bool
	memory  uint64
	cpu     map[string]time.Duration
}

func TestDecode(t *testing.T) {
	tests := []testDecodeCase{
		{name: "git manifest", raw: manifestWith(t)},
		{
			name:   "declared limits",
			raw:    manifestWith(t, edit{old: "manifest: 1\n", replacement: "manifest: 1\nlimits:\n  memory-mib: 128\n  cpu-ms:\n    action: 50\n    on-event: 5000\n"}),
			memory: 128 << 20,
			cpu:    map[string]time.Duration{"action": 50 * time.Millisecond, "on-event": 5 * time.Second},
		},
		{name: "bad manifest", raw: []byte("manifest: 1\n"), wantErr: true},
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
	assert.Equal(t, tt.memory, spec.Memory)
	assert.Equal(t, tt.cpu, spec.CPU)
}
