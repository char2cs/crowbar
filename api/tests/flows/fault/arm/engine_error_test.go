package arm_test

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault/arm"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

func armHandler(
	t *testing.T,
	status int,
	heard *map[string]any,
) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, "/testhooks/fault", r.URL.Path)
		assert.NoError(t, json.NewDecoder(r.Body).Decode(heard))
		w.WriteHeader(status)
	})
}

func serveArm(
	t *testing.T,
	status int,
	heard *map[string]any,
) string {
	t.Helper()
	socket := filepath.Join(flowskit.ShortDir(t), "e.sock")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	server := httptest.NewUnstartedServer(armHandler(t, status, heard))
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return "unix://" + socket
}

type engineErrorCase struct {
	name      string
	status    int
	forced    bool
	forcedTo  string
	forcedErr error
	wantErr   error
}

type locator struct {
	address string
	err     error
}

func (l locator) locate() (
	string,
	error,
) {
	return l.address, l.err
}

func placed(
	address string,
	tc engineErrorCase,
) locator {
	if tc.forced {
		return locator{address: tc.forcedTo, err: tc.forcedErr}
	}
	return locator{address: address}
}

func checkEngineError(
	t *testing.T,
	tc engineErrorCase,
) {
	t.Helper()
	armed := condition.Fault{Kind: condition.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 2}
	var heard map[string]any
	address := serveArm(t, tc.status, &heard)
	err := arm.NewEngineError(placed(address, tc).locate).Arm(t.Context(), armed)
	require.ErrorIs(t, err, tc.wantErr)
	if tc.wantErr == nil {
		require.Equal(t, map[string]any{"op": "POST /v0/projects", "status": float64(503), "times": float64(2)}, heard)
	}
}

func TestEngineError_Arm(t *testing.T) {
	tests := []engineErrorCase{
		{name: "accepted", status: http.StatusNoContent},
		{name: "refused", status: http.StatusBadRequest, wantErr: arm.ErrNotArmed},
		{name: "engine not located", forced: true, forcedErr: testkit.ErrBoom, wantErr: testkit.ErrBoom},
		{name: "address of no scheme", forced: true, forcedTo: "bad", wantErr: client.ErrUnsupportedAddress},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkEngineError(t, tc)
		})
	}
}
