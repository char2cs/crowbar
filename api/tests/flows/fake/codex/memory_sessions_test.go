package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
)

func TestSessions(t *testing.T) {
	stores := map[string]func(t *testing.T) codex.Sessions{
		"memory": func(*testing.T) codex.Sessions { return codex.NewMemorySessions() },
		"file":   func(t *testing.T) codex.Sessions { return codex.NewFileSessions(t.TempDir()) },
	}
	tests := []struct {
		name  string
		apply func(t *testing.T, sessions codex.Sessions)
		want  bool
	}{
		{name: "unseen", apply: func(*testing.T, codex.Sessions) {}, want: false},
		{name: "remembered", apply: func(t *testing.T, s codex.Sessions) { require.NoError(t, s.Remember("s")) }, want: true},
		{name: "refused", apply: func(t *testing.T, s codex.Sessions) {
			require.NoError(t, s.Remember("s"))
			require.NoError(t, s.Refuse("s"))
		}, want: false},
		{name: "a refusal outlasts a later remember", apply: func(t *testing.T, s codex.Sessions) {
			require.NoError(t, s.Refuse("s"))
			require.NoError(t, s.Remember("s"))
		}, want: false},
	}
	for store, open := range stores {
		for _, tc := range tests {
			t.Run(store+"/"+tc.name, func(t *testing.T) {
				sessions := open(t)
				tc.apply(t, sessions)
				require.Equal(t, tc.want, sessions.Known("s"))
			})
		}
	}
}
