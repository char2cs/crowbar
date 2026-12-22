package identity_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
)

type testCheckLimitsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckLimits(t *testing.T) {
	tests := []testCheckLimitsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"memory over the cap", func(m *document.Manifest) { m.Limits.MemoryMiB = 1 << 30 }, "limits.memory-mib"},
		{"negative memory", func(m *document.Manifest) { m.Limits.MemoryMiB = -1 }, "limits.memory-mib"},
		{"unknown export", func(m *document.Manifest) { m.Limits.CPUMs = map[string]int{"nothing": 10} }, "cpu-ms.nothing"},
		{"zero cpu", func(m *document.Manifest) { m.Limits.CPUMs = map[string]int{"serve": 0} }, "cpu-ms.serve"},
		{"declared cpu", func(m *document.Manifest) { m.Limits.CPUMs = map[string]int{"serve": 10} }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckLimitsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := identity.CheckLimits(parsed.Limits)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
