package chat_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
)

func early() time.Time {
	return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}

func late() time.Time {
	return time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
}

func TestEarliest(t *testing.T) {
	cases := map[string]struct {
		in   []time.Time
		want time.Time
	}{
		"none":              {nil, time.Time{}},
		"skips zero values": {[]time.Time{{}, late(), early()}, early()},
		"only zero":         {[]time.Time{{}}, time.Time{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tc.want.Equal(chat.Earliest(tc.in...)))
		})
	}
}

func TestLatest(t *testing.T) {
	cases := map[string]struct {
		in   []time.Time
		want time.Time
	}{
		"none":     {nil, time.Time{}},
		"the last": {[]time.Time{early(), late(), {}}, late()},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tc.want.Equal(chat.Latest(tc.in...)))
		})
	}
}

func TestUndatedConversation(t *testing.T) {
	cases := map[string]struct {
		in   dialogue.Conversation
		want bool
	}{
		"no dates":    {dialogue.Conversation{}, true},
		"first seen":  {dialogue.Conversation{FirstSeenAt: early()}, false},
		"last active": {dialogue.Conversation{LastActiveAt: late()}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, chat.UndatedConversation(tc.in))
		})
	}
}

func TestOldest(t *testing.T) {
	cases := map[string]struct {
		in   chat.Chat
		want time.Time
	}{
		"empty": {chat.Chat{}, time.Time{}},
		"across kinds": {chat.Chat{
			Conversations: []dialogue.Conversation{{FirstSeenAt: late()}},
			Turns:         []turn.Turn{{StartedAt: early().Add(time.Hour)}},
			Prompts:       []dialogue.Prompt{{CreatedAt: early()}},
		}, early()},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tc.want.Equal(chat.Oldest(tc.in)))
		})
	}
}
