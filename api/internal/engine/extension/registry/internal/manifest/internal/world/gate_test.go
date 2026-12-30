package world_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

type testGateCase struct {
	name  string
	data  string
	newer bool
	key   string
}

func TestGate(t *testing.T) {
	tests := []testGateCase{
		{"the supported manifest and world", "manifest: 2\nworld: crowbar:extension/extension@1.1.0\n", false, ""},
		{"an older manifest", "manifest: 1\n", false, "manifest"},
		{"an older world", "manifest: 2\nworld: crowbar:extension/extension@1.0.0\n", false, "world"},
		{"a newer manifest schema", "manifest: 3\n", true, "manifest"},
		{"a newer world", "manifest: 2\nworld: crowbar:extension/extension@1.2.0\n", true, "world"},
		{"an unparsable world is left to later checks", "manifest: 2\nworld: x\n", false, ""},
		{"a document that is not yaml mapping", "manifest: [", false, "document"},
		{"a list as a key beside a merge", "? [a]\n: 1\n<<: {manifest: 1}\n", false, "document"},
		{"a mapping as a key beside a merge", "? {a: 1}\n: 1\n<<: {manifest: 1}\n", false, "document"},
		{"a mapping as a key inside a merged mapping", "<<: {? {a: 1} : 1, <<: {manifest: 1}}\n", false, "document"},
		{"an alias of a list as a key", "a: &k [b]\nb:\n  ? *k\n  : 1\n", false, "document"},
		{"a nested list as a key", "grants:\n  process:\n    - ? [a]\n      : 1\n", false, "document"},
		{"a merge of a plain mapping", "<<: {manifest: 2}\n", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestGateTellsAPersonWhatToDoWithAnOldPackage(t *testing.T) {
	err := world.Gate([]byte("manifest: 2\nworld: crowbar:extension/extension@1.0.0\n"))

	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, "this extension was built for an earlier Crowbar; install a newer version of it", bad.Reason)
}

func (tt testGateCase) run(
	t *testing.T,
) {
	err := world.Gate([]byte(tt.data))

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	if tt.newer {
		var newer world.NeedsNewer
		require.ErrorAs(t, err, &newer)
		assert.Equal(t, tt.key, newer.Key)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, tt.key)
}
