package testutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type linePayload struct {
	Name string `json:"name"`
}

func TestStdioPipe_ChildWritesReachTheParent(t *testing.T) {
	tests := map[string]string{
		"plain":   "hello",
		"unicode": "héllo",
	}
	for name, msg := range tests {
		t.Run(name, func(t *testing.T) {
			in, out, peer := StdioPipe(t)
			require.NotNil(t, in)

			require.NoError(t, peer.Write([]byte(msg)))
			buf := make([]byte, len(msg)+1)
			n, err := out.Read(buf)

			require.NoError(t, err)
			assert.Equal(t, msg+"\n", string(buf[:n]))
		})
	}
}

func TestStdioPipe_ParentWritesReachTheChild(t *testing.T) {
	tests := map[string]string{
		"first":  "one",
		"second": "two",
	}
	for name, msg := range tests {
		t.Run(name, func(t *testing.T) {
			in, _, peer := StdioPipe(t)

			_, err := in.Write([]byte(msg + "\n"))
			require.NoError(t, err)
			got, err := peer.Read()

			require.NoError(t, err)
			assert.Equal(t, msg, string(got))
		})
	}
}

func TestLinePeer_JSONRoundTrip(t *testing.T) {
	in, out, peer := StdioPipe(t)
	require.NotNil(t, in)
	require.NotNil(t, out)

	require.NoError(t, peer.WriteJSON(linePayload{Name: "crowbar"}))
	buf := make([]byte, 64)
	n, err := out.Read(buf)
	require.NoError(t, err)
	_, err = in.Write(buf[:n])
	require.NoError(t, err)
	var got linePayload
	require.NoError(t, peer.ReadJSON(&got))

	assert.Equal(t, linePayload{Name: "crowbar"}, got)
}

func TestLinePeer_ReadJSONRejectsInvalidLines(t *testing.T) {
	in, _, peer := StdioPipe(t)

	_, err := in.Write([]byte("not json\n"))
	require.NoError(t, err)

	var got linePayload
	assert.Error(t, peer.ReadJSON(&got))
}

func TestLinePeer_ReadFailsOnClosedInput(t *testing.T) {
	in, _, peer := StdioPipe(t)
	require.NoError(t, in.Close())

	_, err := peer.Read()

	assert.Error(t, err)
}
