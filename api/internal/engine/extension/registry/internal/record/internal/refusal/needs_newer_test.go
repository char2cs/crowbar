package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestNeedsNewer(t *testing.T) {
	err := refusal.NeedsNewer{ID: "quill"}
	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{"distinct refusal", func(t *testing.T) {
			t.Helper()
			require.ErrorIs(t, err, refusal.ErrNeedsNewer)
			assert.Equal(t, refusal.ExitNeedsNewer, err.Exit())
			assert.Contains(t, err.Error(), "needs a newer Crowbar: quill")
		}},
		{"shares the manifest sentinel", func(t *testing.T) {
			t.Helper()
			assert.Same(t, manifest.ErrNeedsNewer, refusal.ErrNeedsNewer)
			assert.Equal(t, manifest.NeedsNewerReason, refusal.NeedsNewerReason)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
