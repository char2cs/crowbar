package core_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/scope"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestGetChatLog_AChatWithoutTurns(t *testing.T) {
	r := newCoreRig(nil)

	text, err := r.call("get_chat_log", `{"chatId":"other"}`)

	require.NoError(t, err)
	require.Equal(t, "This chat has no turns yet.", text)
}

func TestGetChatLog_ReadFailure(t *testing.T) {
	r := newCoreRig(nil)
	r.logs.err = errors.New("ledger unreadable")

	_, err := r.call("get_chat_log", `{"chatId":"other"}`)

	require.ErrorContains(t, err, "ledger unreadable")
}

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
		{name: "a thread of this chat", chat: "thread", want: scope.ErrOwnThread},
		{name: "a thread of a thread of this chat", chat: "deep", want: scope.ErrOwnThread},
		{name: "a chat outside the visible folders", chat: "outside", want: scope.ErrOutOfScope},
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

func TestRegression_OnlyTheMentionedThreadOpensToTheThreadItWasMentionedIn(t *testing.T) {
	tests := []struct {
		name     string
		mentions map[string]string
		chat     string
		want     error
	}{
		{name: "a thread of another folder", mentions: map[string]string{"self": "outside"}, chat: "outside"},
		{name: "a thread of another space", mentions: map[string]string{"self": "ghost"}, chat: "ghost"},
		{name: "a thread of this chat", mentions: map[string]string{"self": "thread"}, chat: "thread"},
		{name: "a thread below the mentioned one", mentions: map[string]string{"self": "thread"}, chat: "deep", want: scope.ErrOwnThread},
		{name: "another thread of that folder", mentions: map[string]string{"self": "ghost"}, chat: "outside", want: scope.ErrOutOfScope},
		{name: "what the chat above was told", mentions: map[string]string{"above": "outside"}, chat: "outside", want: scope.ErrOutOfScope},
		{name: "what the mentioned one was told", mentions: map[string]string{"self": "other", "other": "outside"}, chat: "outside", want: scope.ErrOutOfScope},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newCoreRig(nil)
			r.logs.turns, r.logs.mentions = turns(1), tc.mentions

			text, err := r.call("get_chat_log", fmt.Sprintf(`{"chatId":%q}`, tc.chat))

			require.ErrorIs(t, err, tc.want)
			require.Equal(t, tc.want == nil, strings.Contains(text, "turn-1"))
		})
	}
}

func TestGetChatLog_AnUnreadableRecordOpensNothing(t *testing.T) {
	r := newCoreRig(nil)
	r.logs.mentionErr = errors.New("ledger unreadable")

	_, err := r.call("get_chat_log", `{"chatId":"outside"}`)

	require.ErrorContains(t, err, "ledger unreadable")
	require.Empty(t, r.logs.read)
}

func TestText_RendersTurnsIndentedAndCapped(t *testing.T) {
	r := newCoreRig(nil)
	body := strings.Repeat("x", 800) + strings.Repeat("y", 42)
	r.logs.turns = []chat.Turn{
		{Speaker: "assistant (claude)", Body: "line one\r\nline two"},
		{Speaker: "user", Body: body},
	}

	text, err := r.call("get_chat_log", `{"chatId":"other"}`)

	require.NoError(t, err)
	require.Contains(t, text, "assistant (claude): line one\n  line two\n\n")
	require.Contains(t, text, "user: "+strings.Repeat("x", 800)+"… [shortened; 42 characters not shown]\n\n")
	require.NotContains(t, text, "y")
}

func TestRecentWindow(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		args     string
		note     string
		first    string
		absent   string
		rendered int
	}{
		{
			name: "newest turns first window says what it dropped", total: 63, args: `{"chatId":"other"}`,
			note:  "Showing turns 44-63 of 63, oldest first. 43 older turns not shown — call get_chat_log with offset=20 for the 20 before these.\n",
			first: "turn-44\n", absent: "turn-43\n", rendered: 20,
		},
		{
			name: "pages backwards", total: 63, args: `{"chatId":"other","offset":20}`,
			note:  "Showing turns 24-43 of 63, oldest first. 23 older turns not shown — call get_chat_log with offset=40 for the 20 before these.\n",
			first: "turn-24\n", absent: "turn-44\n", rendered: 20,
		},
		{
			name: "reaching the start", total: 25, args: `{"chatId":"other","offset":20}`,
			note:  "Showing turns 1-5 of 25, oldest first. Nothing older exists.\n",
			first: "turn-1\n", absent: "turn-6\n", rendered: 5,
		},
		{
			name: "whole chat", total: 5, args: `{"chatId":"other"}`,
			note: "Showing all 5 turns, oldest first.\n", first: "turn-1\n", absent: "turn-6\n", rendered: 5,
		},
		{
			name: "negative offset reads the newest page", total: 5, args: `{"chatId":"other","offset":-1}`,
			note: "Showing all 5 turns, oldest first.\n", first: "turn-5\n", absent: "turn-6\n", rendered: 5,
		},
		{
			name: "oversized limit is capped", total: 90, args: `{"chatId":"other","limit":99999}`,
			note:  "Showing turns 41-90 of 90, oldest first. 40 older turns not shown — call get_chat_log with offset=50 for the 40 before these.\n",
			first: "turn-90\n", absent: "turn-40\n", rendered: 50,
		},
		{
			name: "limit narrows the window", total: 10, args: `{"chatId":"other","limit":2}`,
			note:  "Showing turns 9-10 of 10, oldest first. 8 older turns not shown — call get_chat_log with offset=2 for the 2 before these.\n",
			first: "turn-10\n", absent: "turn-8\n", rendered: 2,
		},
		{
			name: "offset beyond the end", total: 5, args: `{"chatId":"other","offset":99}`,
			note:  "No turns at that offset; there are 5 in total. Call get_chat_log with offset below 5.\n",
			first: "No turns", absent: "user:", rendered: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newCoreRig(nil)
			r.logs.turns = turns(tc.total)

			text, err := r.call("get_chat_log", tc.args)

			require.NoError(t, err)
			require.True(t, strings.HasPrefix(text, tc.note), text)
			require.Equal(t, tc.rendered, strings.Count(text, "user: turn-"))
			require.Contains(t, text, tc.first)
			require.NotContains(t, text, tc.absent)
		})
	}
}
