package decorationwire_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type subtitleCase struct {
	name  string
	given wittypes.Subtitle
	want  string
	fails bool
}

func (c subtitleCase) check(
	t *testing.T,
) {
	wired, err := decorationwire.FromSubtitle(c.given)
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

func TestSubtitle(t *testing.T) {
	tests := []subtitleCase{
		{name: "tones are named", given: wittypes.Subtitle{Segments: []wittypes.Segment{{Text: "a", Tone: wittypes.ToneAccent}}}, want: `{"segments":[{"text":"a","tone":"accent","mono":false}],"priority":0}`},
		{name: "a tone without a name", given: wittypes.Subtitle{Segments: []wittypes.Segment{{Tone: 99}}}, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
