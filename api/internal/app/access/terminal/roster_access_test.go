package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

type fakeIndex struct {
	threads map[string][]string
	spaces  map[string][]string
	states  map[string]string
}

func (i fakeIndex) ListSessionsForThread(
	threadID string,
) []string {
	return i.threads[threadID]
}

func (i fakeIndex) ListSessionsForSpace(
	spaceID string,
) []string {
	return i.spaces[spaceID]
}

func (i fakeIndex) StateOf(
	sessionID string,
) (
	string,
	bool,
) {
	state, ok := i.states[sessionID]
	return state, ok
}

func TestRoster(t *testing.T) {
	index := fakeIndex{
		threads: map[string][]string{"thread-1": {"a", "gone", "b"}},
		spaces:  map[string][]string{"space-1": {"c"}},
		states:  map[string]string{"a": "active", "b": "detached", "c": "suspended"},
	}
	roster := accessterminal.NewRoster(index)

	tests := []struct {
		name string
		list func() []accessterminal.Session
		want []accessterminal.Session
	}{
		{
			name: "thread sessions skip ones that vanished",
			list: func() []accessterminal.Session { return roster.ForThread("thread-1") },
			want: []accessterminal.Session{{ID: "a", State: "active"}, {ID: "b", State: "detached"}},
		},
		{
			name: "space sessions carry their state",
			list: func() []accessterminal.Session { return roster.ForSpace("space-1") },
			want: []accessterminal.Session{{ID: "c", State: "suspended"}},
		},
		{
			name: "unknown owner lists nothing",
			list: func() []accessterminal.Session { return roster.ForThread("other") },
			want: []accessterminal.Session{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.list())
		})
	}
}
