package legacychat_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
)

var (
	early = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	late  = time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
)

func TestEarliest(t *testing.T) {
	cases := map[string]struct {
		in   []time.Time
		want time.Time
	}{
		"none":              {nil, time.Time{}},
		"skips zero values": {[]time.Time{{}, late, early}, early},
		"only zero":         {[]time.Time{{}}, time.Time{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tc.want.Equal(legacychat.Earliest(tc.in...)))
		})
	}
}

func TestLatest(t *testing.T) {
	cases := map[string]struct {
		in   []time.Time
		want time.Time
	}{
		"none":     {nil, time.Time{}},
		"the last": {[]time.Time{early, late, {}}, late},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tc.want.Equal(legacychat.Latest(tc.in...)))
		})
	}
}

func TestUndatedConversation(t *testing.T) {
	cases := map[string]struct {
		in   dialogue.Conversation
		want bool
	}{
		"no dates":    {dialogue.Conversation{}, true},
		"first seen":  {dialogue.Conversation{FirstSeenAt: early}, false},
		"last active": {dialogue.Conversation{LastActiveAt: late}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, legacychat.UndatedConversation(tc.in))
		})
	}
}

func TestOldest(t *testing.T) {
	cases := map[string]struct {
		in   legacychat.Chat
		want time.Time
	}{
		"empty": {legacychat.Chat{}, time.Time{}},
		"across kinds": {legacychat.Chat{
			Conversations: []dialogue.Conversation{{FirstSeenAt: late}},
			Turns:         []turn.Turn{{StartedAt: early.Add(time.Hour)}},
			Prompts:       []dialogue.Prompt{{CreatedAt: early}},
		}, early},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, tc.want.Equal(legacychat.Oldest(tc.in)))
		})
	}
}
