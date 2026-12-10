package engine

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEscapedImage(t *testing.T) {
	carriers := map[int]struct{}{10: {}}
	tests := []struct {
		name string
		line string
		want Member
		ok   bool
	}{
		{name: "provider outside the fakes", line: " 10 /opt/host/claude", want: Member{PID: 10, Command: "/opt/host/claude"}, ok: true},
		{name: "provider among the fakes", line: " 10 /fakes/claude"},
		{name: "provider of another engine", line: " 11 /opt/host/claude"},
		{name: "not a provider", line: " 10 /opt/host/sleep"},
		{name: "malformed line", line: "garbage"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			member, ok := escapedImage(tc.line, carriers, "/fakes")

			require.Equal(t, tc.ok, ok)
			require.Equal(t, tc.want, member)
		})
	}
}
