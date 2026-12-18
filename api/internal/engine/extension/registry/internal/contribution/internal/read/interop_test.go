package read_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

const forgeRef = "crowbar:forge/hosting@1.0.0"

func providing(t *testing.T) []byte {
	t.Helper()
	listed := manifestWith(t, "storage-version: 1", "  interfaces/hosting.json: "+strings.Repeat("a", 64)+"\nstorage-version: 1")
	return bytes.Replace(listed, []byte("provides: []\nuses: []"), []byte("provides: ["+forgeRef+"]\nuses: [{iface: "+forgeRef+"}]"), 1)
}

func TestReadLoadsProvidedInterfacesAndUses(t *testing.T) {
	body := []byte(`{"functions":[{"name":"pull-request-for"}],"events":[{"name":"forge.pr-changed","schema":{}}]}`)
	reader := read.NewReader(pack{manifest: providing(t), files: map[string][]byte{"interfaces/hosting.json": body}})

	offer, _, _, err := reader.Read(bundle.Unpacked{ID: gitID})

	require.NoError(t, err)
	require.Len(t, offer.Provides, 1)
	assert.Equal(t, forgeRef, offer.Provides[0].Ref)
	assert.Equal(t, "pull-request-for", offer.Provides[0].Functions[0].Name)
	assert.Equal(t, "forge.pr-changed", offer.Provides[0].Events[0].Name)
	assert.Equal(t, []string{forgeRef}, offer.Uses)
}

func TestReadRefusesAnInterfaceThatCannotBeLoaded(t *testing.T) {
	tests := []struct {
		name string
		pack pack
	}{
		{"missing file", pack{manifest: providing(t), missing: "interfaces/hosting.json"}},
		{"not json", pack{manifest: providing(t), files: map[string][]byte{"interfaces/hosting.json": []byte("nope")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := read.NewReader(tt.pack).Read(bundle.Unpacked{ID: gitID})

			require.ErrorContains(t, err, "interface "+forgeRef)
		})
	}
}
