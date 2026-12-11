package mcp_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestScope_Readable(t *testing.T) {
	tests := []struct {
		name string
		chat string
	}{
		{name: "the chat this one hangs off", chat: "above"},
		{name: "a sibling thread", chat: "sibling"},
		{name: "an unrelated chat in a visible folder", chat: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newCoreRig(nil)
			r.logs.turns = turns(1)

			text, err := r.call("get_chat_log", fmt.Sprintf(`{"chatId":%q}`, tc.chat))

			require.NoError(t, err)
			require.Contains(t, text, "turn-1")
			require.Equal(t, []string{tc.chat}, r.logs.read)
		})
	}
}

func TestScope_Refused(t *testing.T) {
	tests := []struct {
		name string
		chat string
		want error
	}{
		{name: "a thread of this chat", chat: "thread", want: mcp.ErrOwnThread},
		{name: "a thread of a thread of this chat", chat: "deep", want: mcp.ErrOwnThread},
		{name: "a chat outside the visible folders", chat: "outside", want: mcp.ErrOutOfScope},
		{name: "a chat the tree does not know", chat: "ghost", want: problem.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newCoreRig(nil)
			r.logs.turns = turns(3)

			_, err := r.call("get_chat_log", fmt.Sprintf(`{"chatId":%q}`, tc.chat))

			require.ErrorIs(t, err, tc.want)
			require.Empty(t, r.logs.read)
		})
	}
}
