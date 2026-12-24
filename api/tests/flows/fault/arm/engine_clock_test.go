package arm_test

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/fault/arm"
	"github.com/char2cs/crowbar/api/tests/flows/fault/proxy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveClock(
	t *testing.T,
	status int,
	heard *map[string]any,
) string {
	t.Helper()
	socket := filepath.Join(flowskit.ShortDir(t), "e.sock")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, "/testhooks/clock", r.URL.Path)
		assert.Equal(t, http.MethodPost, r.Method)
		assert.NoError(t, json.NewDecoder(r.Body).Decode(heard))
		w.WriteHeader(status)
	}))
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return "unix://" + socket
}

func advanceAgainst(
	t *testing.T,
	status int,
	by time.Duration,
) (
	heard map[string]any,
	err error,
) {
	t.Helper()
	address := serveClock(t, status, &heard)
	err = arm.NewEngineClock(locator{address: address}.locate).Advance(t.Context(), by)
	return heard, err
}

func TestEngineClockAdvance(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		by         time.Duration
		wantErr    error
		wantMillis float64
	}{
		{name: "accepted", status: http.StatusNoContent, by: 1500 * time.Millisecond, wantMillis: 1500},
		{name: "refused", status: http.StatusBadRequest, by: time.Second, wantErr: arm.ErrEngineClockRefused, wantMillis: 1000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			heard, err := advanceAgainst(t, tc.status, tc.by)

			require.ErrorIs(t, err, tc.wantErr)
			assert.InDelta(t, tc.wantMillis, heard["millis"], 0)
		})
	}
}

func TestEngineClockRefusesLessThanAMillisecond(t *testing.T) {
	heard, err := advanceAgainst(t, http.StatusNoContent, time.Microsecond)

	require.ErrorIs(t, err, proxy.ErrAdvanceTooSmall)
	assert.Empty(t, heard)
}

func TestEngineClockAdvanceFailures(t *testing.T) {
	cases := []struct {
		name  string
		where locator
	}{
		{name: "locate fails", where: locator{err: fault.ErrNoHandler}},
		{name: "unsupported address", where: locator{address: "ftp://x"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clock := arm.NewEngineClock(tc.where.locate)

			require.Error(t, clock.Advance(t.Context(), time.Second))
		})
	}
}

func TestEngineClockAdvanceWithoutARunningEngine(t *testing.T) {
	abandoned := filepath.Join(flowskit.ShortDir(t), "k.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: abandoned, Net: "unix"})
	require.NoError(t, err)
	listener.SetUnlinkOnClose(false)
	require.NoError(t, listener.Close())
	cases := []struct {
		name   string
		socket string
	}{
		{name: "killed engine left its socket", socket: abandoned},
		{name: "engine never started", socket: filepath.Join(flowskit.ShortDir(t), "none.sock")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clock := arm.NewEngineClock(locator{address: "unix://" + tc.socket}.locate)

			require.NoError(t, clock.Advance(t.Context(), time.Second))
		})
	}
}
