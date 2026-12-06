package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
)

func TestMemorySessions(t *testing.T) {
	tests := []struct {
		name  string
		apply func(sessions codex.Sessions)
		want  bool
	}{
		{name: "unseen", apply: func(codex.Sessions) {}, want: false},
		{name: "remembered", apply: func(s codex.Sessions) { s.Remember("s") }, want: true},
		{name: "refused", apply: func(s codex.Sessions) { s.Remember("s"); s.Refuse("s") }, want: false},
		{name: "a refusal outlasts a later remember", apply: func(s codex.Sessions) { s.Refuse("s"); s.Remember("s") }, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sessions := codex.NewMemorySessions()
			tc.apply(sessions)
			require.Equal(t, tc.want, sessions.Known("s"))
		})
	}
}
