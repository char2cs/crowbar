package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestDecode_Keys(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "unknown top level key", old: "uses: []", replacement: "uses: []\nbogus: 1", key: "bogus"},
		{name: "unknown nested key", old: "folders:     { owner: true,", replacement: "folders:     { owner: true, bogus: 1,", key: "bogus"},
		{name: "unknown key in a list item", old: "{ id: forge-poll,", replacement: "{ bogus: 1, id: forge-poll,", key: "bogus"},
		{name: "value of the wrong type", old: "storage-version: 1", replacement: "storage-version: many", key: "line 23"},
		{name: "key declared twice", old: "id: git", replacement: "id: git\nid: git", key: "line 3"},
	})
}

func TestDecode_Documents(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "empty", data: ""},
		{name: "only whitespace", data: "  \n"},
		{name: "second document", data: gitManifest(t) + "---\nid: other\n"},
		{name: "not a mapping", data: "- a\n- b\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifest.Parse([]byte(tc.data))

			require.ErrorIs(t, err, manifest.ErrBadPackage)
			assert.NotEmpty(t, err.Error())
		})
	}
}

func TestDecode_NamesTheLine(t *testing.T) {
	_, err := manifest.Parse(edited(t, "uses: []", "uses: []\nbogus: 1"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "bogus")
}
