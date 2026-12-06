package codex_test

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLinesAreReadWhole(t *testing.T) {
	tests := []struct {
		name  string
		write func(r *rig)
	}{
		{
			name: "a line far longer than a scanner token",
			write: func(r *rig) {
				r.write(`{"jsonrpc":"2.0","id":"big","method":"thread/start","params":{"cwd":"` + strings.Repeat("x", 300_000) + `"}}`)
			},
		},
		{
			name: "a last line without a line break",
			write: func(r *rig) {
				_, err := io.WriteString(r.input, `{"jsonrpc":"2.0","id":"big","method":"thread/start"}`)
				require.NoError(t, err)
				require.NoError(t, r.input.Close())
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, "steps: [{do: hang}]\n")
			tc.write(r)
			reply := r.next()
			require.Equal(t, `"big"`, string(reply.ID))
			require.NotEmpty(t, reply.Result["thread"])
		})
	}
}
