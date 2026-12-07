package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestGate_NeedsNewer(t *testing.T) {
	tests := []struct {
		name        string
		old         string
		replacement string
		key         string
	}{
		{name: "newer manifest version", old: "manifest: 1", replacement: "manifest: 2", key: "manifest"},
		{name: "newer manifest with keys this Crowbar does not know", old: "manifest: 1", replacement: "manifest: 2\nfuture: true", key: "manifest"},
		{name: "newer world patch", old: "extension@1.0.0", replacement: "extension@1.0.1", key: "world"},
		{name: "newer world minor", old: "extension@1.0.0", replacement: "extension@1.1.0", key: "world"},
		{name: "newer world major", old: "extension@1.0.0", replacement: "extension@2.0.0", key: "world"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifest.Parse(edited(t, tc.old, tc.replacement))

			require.ErrorIs(t, err, manifest.ErrNeedsNewer)
			require.NotErrorIs(t, err, manifest.ErrBadPackage)
			var newer manifest.NeedsNewer
			require.ErrorAs(t, err, &newer)
			assert.Equal(t, tc.key, newer.Key)
		})
	}
}

func TestGate_IgnoresWorldsItCannotRead(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "world of another package", old: "crowbar:extension/extension@1.0.0", replacement: "crowbar:other/extension@9.0.0", key: "world"},
		{name: "manifest not a number", old: "manifest: 1", replacement: "manifest: one", key: "line 1"},
	})
}
