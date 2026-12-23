package decorationwire_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type badgeCase struct {
	name  string
	given wittypes.Badge
	want  string
	fails bool
}

func (c badgeCase) check(
	t *testing.T,
) {
	wired, err := decorationwire.FromBadge(c.given)
	require.Equal(t, c.fails, err != nil)
	if c.fails {
		return
	}
	data, err := json.Marshal(wired)
	require.NoError(t, err)
	restored, err := wired.Wit()

	require.NoError(t, err)
	require.Equal(t, c.want, string(data))
	require.Equal(t, c.given, restored)
}

func TestBadge(t *testing.T) {
	tests := []badgeCase{
		{name: "unset options are left out", given: wittypes.Badge{}, want: `{"tone":"neutral","lead":false,"compact":false}`},
		{name: "a tone without a name", given: wittypes.Badge{Tone: 99}, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
