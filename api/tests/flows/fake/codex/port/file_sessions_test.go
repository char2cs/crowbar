package port_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"
)

func TestFileSessionsOutliveTheProcessThatWroteThem(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, port.NewFileSessions(dir).Remember("s"))
	require.True(t, port.NewFileSessions(dir).Known("s"))
}

func TestFileSessions(t *testing.T) {
	tests := []struct {
		name  string
		apply func(t *testing.T, sessions port.Sessions)
		want  bool
	}{
		{name: "unseen", apply: func(
			*testing.T,
			port.Sessions,
		) {
		}, want: false},
		{name: "remembered", apply: func(
			t *testing.T,
			s port.Sessions,
		) {
			t.Helper()
			require.NoError(t, s.Remember("s"))
		}, want: true},
		{name: "refused", apply: func(
			t *testing.T,
			s port.Sessions,
		) {
			t.Helper()
			require.NoError(t, s.Remember("s"))
			require.NoError(t, s.Refuse("s"))
		}, want: false},
		{name: "a refusal outlasts a later remember", apply: func(
			t *testing.T,
			s port.Sessions,
		) {
			t.Helper()
			require.NoError(t, s.Refuse("s"))
			require.NoError(t, s.Remember("s"))
		}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sessions := port.NewFileSessions(t.TempDir())
			tc.apply(t, sessions)
			require.Equal(t, tc.want, sessions.Known("s"))
		})
	}
}
