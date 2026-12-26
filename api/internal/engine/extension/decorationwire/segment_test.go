package decorationwire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestSegmentWit(t *testing.T) {
	tests := []struct {
		name  string
		given decorationwire.Segment
		want  wittypes.Segment
		fails bool
	}{
		{name: "a named tone", given: decorationwire.Segment{Text: "a", Tone: "positive", Mono: true}, want: wittypes.Segment{Text: "a", Tone: wittypes.TonePositive, Mono: true}},
		{name: "a tone nobody knows", given: decorationwire.Segment{Tone: "loud"}, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.given.Wit()

			require.Equal(t, tt.fails, err != nil)
			require.Equal(t, tt.want, got)
		})
	}
}
