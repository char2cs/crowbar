package pair

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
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

	require.NoError(t, runPair(socket, &out, 0, inColor))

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

type pictureCase struct {
	name    string
	picture []string
	columns int
	drawn   bool
}

func TestRunPairDrawsThePictureWhereItFits(t *testing.T) {
	picture := []string{"101", "010", "101"}
	cases := []pictureCase{
		{name: "a terminal as wide as the picture", picture: picture, columns: 11, drawn: true},
		{name: "a narrower terminal", picture: picture, columns: 10},
		{name: "no terminal", picture: picture, columns: 0},
		{name: "a daemon without a picture", columns: 80},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			checkPicture(t, tt)
		})
	}
}

func checkPicture(
	t *testing.T,
	tt pictureCase,
) {
	t.Helper()
	socket := testutil.ServeUnix(t, http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_ = json.NewEncoder(w).Encode(client.Envelope[mintCodeResponse]{
			Success: true,
			Data:    mintCodeResponse{Code: "123456", Picture: tt.picture},
		})
	}))
	var out bytes.Buffer

	require.NoError(t, runPair(socket, &out, tt.columns, inBlocks))

	drawing, text, found := strings.Cut(out.String(), "Pairing code")
	require.True(t, found)
	assert.Contains(t, text, "123456")
	assert.Equal(t, tt.drawn, strings.Contains(drawing, "█"))
}
