package shortcut_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/shortcut"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

type checkCase struct {
	name string
	held shortcut.Declaration
	key  string
}

func TestCheck(t *testing.T) {
	tests := []checkCase{
		{name: "own and Crowbar's", held: shortcut.Declaration{When: visibility.List{"thread"}, Show: []string{"a.log", "tabs.openFile"}}},
		{name: "no when", held: shortcut.Declaration{Show: []string{"a.log"}}, key: "contributes.shortcuts[0].when"},
		{name: "nothing shown", held: shortcut.Declaration{When: visibility.List{"thread"}}, key: "contributes.shortcuts[0].show"},
		{name: "an unknown command", held: shortcut.Declaration{When: visibility.List{"thread"}, Show: []string{"b.log"}}, key: "contributes.shortcuts[0].show"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt checkCase) run(
	t *testing.T,
) {
	err := shortcut.Check([]string{"a.log"}, []shortcut.Declaration{tt.held})

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, tt.key, bad.Key)
}
