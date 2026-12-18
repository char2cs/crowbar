package health_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"

	"github.com/stretchr/testify/require"
)

func readyAddress(
	t *testing.T,
	chunks []string,
) (
	address string,
	ready bool,
) {
	t.Helper()
	writer := health.NewReadyWriter()
	for _, chunk := range chunks {
		n, err := writer.Write([]byte(chunk))
		require.NoError(t, err)
		require.Len(t, chunk, n)
	}
	select {
	case address = <-writer.Address():
		return address, true
	default:
		return "", false
	}
}

func TestReadyWriter(t *testing.T) {
	tests := []struct {
		name      string
		chunks    []string
		want      string
		wantReady bool
	}{
		{name: "one line", chunks: []string{"crowbar: ready address=unix:///s\n"}, want: "unix:///s", wantReady: true},
		{
			name:   "split across writes",
			chunks: []string{"noise\ncrowbar: re", "ady address=unix:///t", "\n"},
			want:   "unix:///t", wantReady: true,
		},
		{name: "first ready wins", chunks: []string{"crowbar: ready address=a\ncrowbar: ready address=b\n"}, want: "a", wantReady: true},
		{name: "partial line is not ready", chunks: []string{"crowbar: ready address=unix:///s"}},
		{name: "other lines", chunks: []string{"listening\n"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			address, ready := readyAddress(t, tc.chunks)
			require.Equal(t, tc.wantReady, ready)
			require.Equal(t, tc.want, address)
		})
	}
}
