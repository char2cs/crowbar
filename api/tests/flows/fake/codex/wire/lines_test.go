package wire_test

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestLinesAreReadWhole(t *testing.T) {
	tests := []struct {
		name  string
		write func(r *testkit.Rig)
	}{
		{
			name: "a line far longer than a scanner token",
			write: func(r *testkit.Rig) {
				r.Write(`{"jsonrpc":"2.0","id":"big","method":"thread/start","params":{"cwd":"` + strings.Repeat("x", 300_000) + `"}}`)
			},
		},
		{
			name: "a last line without a line break",
			write: func(r *testkit.Rig) {
				_, err := io.WriteString(r.Input, `{"jsonrpc":"2.0","id":"big","method":"thread/start"}`)
				require.NoError(t, err)
				require.NoError(t, r.Input.Close())
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, "steps: [{do: hang}]\n")
			tc.write(r)
			reply := r.Next()
			require.Equal(t, `"big"`, string(reply.ID))
			require.NotEmpty(t, reply.Result["thread"])
		})
	}
}
