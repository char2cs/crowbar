package provider

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCarriedProvider(t *testing.T) {
	carriers := map[int]struct{}{10: {}}
	tests := []struct {
		name string
		line string
		want int
		ok   bool
	}{
		{name: "provider with a path", line: " 10 /opt/my host/claude", want: 10, ok: true},
		{name: "provider found on the search path", line: " 10 claude", want: 10, ok: true},
		{name: "provider of another engine", line: " 11 /opt/host/claude", want: 11},
		{name: "not a provider", line: " 10 /opt/host/sleep", want: 10},
		{name: "malformed line", line: "garbage"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pid, ok := carriedProvider(tc.line, carriers)

			require.Equal(t, tc.ok, ok)
			require.Equal(t, tc.want, pid)
		})
	}
}

func TestProgramOf(t *testing.T) {
	self, err := filepath.EvalSymlinks(os.Args[0])
	require.NoError(t, err)

	require.Equal(t, self, programOf(t.Context(), os.Getpid()))
	require.Empty(t, programOf(t.Context(), 0))
}
