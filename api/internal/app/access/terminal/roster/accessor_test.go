package roster_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	terminalroster "github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
)

type fakeIndex struct {
	owners map[string][]string
	states map[string]string
}

func (i fakeIndex) ListSessionsOf(
	owner string,
) []string {
	return i.owners[owner]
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
		owners: map[string][]string{"thread-1": {"a", "gone", "b"}, "space-1": {"c"}, "row-1": {"d"}},
		states: map[string]string{"a": "active", "b": "detached", "c": "suspended", "d": "active"},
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
			name: "a row lists its own",
			list: func() []terminalroster.Session { return roster.ForRow("row-1") },
			want: []terminalroster.Session{{ID: "d", State: "active"}},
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
