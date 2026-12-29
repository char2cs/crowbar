package brush

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

func TestCutUpKeepsEveryByteAndFollowsTheSeed(t *testing.T) {
	frame := "\x1b[2K❯\u00a0half a thought"
	require.Equal(t, []string{frame}, cutUp(frame, 1, nil))
	seen := map[string]bool{}
	for number := range uint64(50) {
		pieces := cutUp(frame, number, &fake.Pieces{Seed: 7, Cuts: 3})

		require.Len(t, pieces, 4)
		require.Equal(t, frame, strings.Join(pieces, ""))
		require.NotContains(t, pieces, "")
		require.Equal(t, pieces, cutUp(frame, number, &fake.Pieces{Seed: 7, Cuts: 3}))
		seen[strings.Join(pieces, "|")] = true
	}
	require.Greater(t, len(seen), 40)
	require.Equal(t, []string{"a", "b"}, cutUp("ab", 1, &fake.Pieces{Cuts: 9}))
}

func TestCompleteKnowsAnOpenSequence(t *testing.T) {
	for piece, want := range map[string]bool{
		"words": true, "\x1b[2K": true, "❯": true, "\x1b": false, "\x1b[": false, "\x1b[12": false, "\xe2\x9d": false,
	} {
		require.Equal(t, want, complete(piece), "%q", piece)
	}
}
