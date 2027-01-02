package chatlog_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

func TestExcerpt(t *testing.T) {
	many := make([]chatlog.Turn, 25)
	for i := range many {
		many[i] = chatlog.Turn{Speaker: "user", Body: "hi"}
	}
	cases := []struct {
		name  string
		turns []chatlog.Turn
		head  string
		shown int
	}{
		{name: "an empty thread", head: "The last 0 of 0 turns"},
		{name: "a short one", turns: many[:2], head: "The last 2 of 2 turns", shown: 2},
		{name: "a long one", turns: many, head: "The last 20 of 25 turns", shown: 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := chatlog.Excerpt(tc.turns)

			assert.True(t, strings.HasPrefix(got, tc.head), got)
			assert.Equal(t, tc.shown, strings.Count(got, "user: hi\n\n"))
		})
	}
}
