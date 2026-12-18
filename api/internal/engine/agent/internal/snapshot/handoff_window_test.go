package snapshot_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/turn"
)

func TestHandoffWindowOfALongConversation(t *testing.T) {
	const total = 27
	ask := turnAt(0, turn.RoleUser, "the ask")
	cases := []struct {
		name      string
		turns     []ledger.Turn
		via       assembleFunc
		pinned    bool
		oldest    int
		omitted   int
		unchanged bool
	}{
		{name: "fresh keeps only the most recent turns", turns: numbered(total), via: fresh, oldest: 8, omitted: 7},
		{
			name: "fresh keeps the first user ask pinned", turns: append([]ledger.Turn{ask}, numbered(total-1)...), via: fresh,
			pinned: true, oldest: 8, omitted: 7,
		},
		{
			name: "resumed does not pin", turns: append([]ledger.Turn{ask}, numbered(total-1)...),
			via: resumed, oldest: 7, omitted: 7,
		},
		{name: "a conversation at the cap is unchanged", turns: numbered(20), via: fresh, oldest: 1, unchanged: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := assembler(knownThread(), fakeTurns{turns: c.turns}, fakeStates{})

			got, err := c.via(t.Context(), a, time.Unix(-1, 0).UTC())

			require.NoError(t, err)
			assert.Equal(t, !c.unchanged, strings.Contains(got, `get_chat_log with chatId="t1"`))
			assert.Equal(t, c.pinned, strings.Contains(got, "user: the ask"))
			assert.NotContains(t, got, fmt.Sprintf("assistant: turn-%d\n", c.oldest-1))
			assert.Contains(t, got, fmt.Sprintf("assistant: turn-%d\n", c.oldest))
			assert.Equal(t, !c.unchanged, strings.Contains(got, fmt.Sprintf("[%d earlier turns are omitted", c.omitted)))
		})
	}
}
