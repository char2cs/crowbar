package roster_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	terminalroster "github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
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
	roster := terminalroster.New(index)

	tests := []struct {
		name string
		list func() []terminalroster.Session
		want []terminalroster.Session
	}{
		{
			name: "thread sessions skip ones that vanished",
			list: func() []terminalroster.Session { return roster.ForThread("thread-1") },
			want: []terminalroster.Session{{ID: "a", State: "active"}, {ID: "b", State: "detached"}},
		},
		{
			name: "space sessions carry their state",
			list: func() []terminalroster.Session { return roster.ForSpace("space-1") },
			want: []terminalroster.Session{{ID: "c", State: "suspended"}},
		},
		{
			name: "unknown owner lists nothing",
			list: func() []terminalroster.Session { return roster.ForThread("other") },
			want: []terminalroster.Session{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.list())
		})
	}
}
