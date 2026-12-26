package pair

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunPair(t *testing.T) {
	const fingerprint = "SHA256:aaaa bbbb cccc dddd eeee ffff"
	paths := make(chan string, 1)
	socket := testutil.ServeUnix(t, http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		paths <- r.URL.Path
		_ = json.NewEncoder(w).Encode(client.Envelope[mintCodeResponse]{
			Success: true,
			Data:    mintCodeResponse{Code: "123456", ServerFingerprint: fingerprint, Addresses: []string{"192.168.1.20:3737"}},
		})
	}))
	var out bytes.Buffer

	require.NoError(t, runPair(socket, &out))

	assert.Equal(t, "/v1/pair/code", <-paths)
	tests := []struct {
		name string
		want string
	}{
		{name: "code", want: "123456"},
		{name: "address a device dials", want: "192.168.1.20:3737"},
		{name: "daemon fingerprint", want: fingerprint},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Contains(t, out.String(), tt.want)
		})
	}
}
