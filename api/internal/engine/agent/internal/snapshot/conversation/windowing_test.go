package conversation_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func TestHandoffWindowOfALongConversation(t *testing.T) {
	const total = 27
	ask := TurnAt(0, turn.RoleUser, "the ask")
	cases := []struct {
		name       string
		TurnSource []ledger.Turn
		via        AssembleFunc
		pinned     bool
		oldest     int
		omitted    int
		unchanged  bool
	}{
		{name: "fresh keeps only the most recent turns", TurnSource: Numbered(total), via: Fresh, oldest: 8, omitted: 7},
		{
			name: "fresh keeps the first user ask pinned", TurnSource: append([]ledger.Turn{ask}, Numbered(total-1)...), via: Fresh,
			pinned: true, oldest: 8, omitted: 7,
		},
		{
			name: "resumed does not pin", TurnSource: append([]ledger.Turn{ask}, Numbered(total-1)...),
			via: Resumed, oldest: 7, omitted: 7,
		},
		{name: "a conversation at the cap is unchanged", TurnSource: Numbered(20), via: Fresh, oldest: 1, unchanged: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := Assembler(KnownThread(), FakeTurns{TurnSource: c.TurnSource}, FakeStates{})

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
