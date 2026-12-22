package health_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/health"

	"github.com/stretchr/testify/require"
)

const (
	healthOK       = `{"data":{"status":"ok"}}`
	healthStarting = `{"data":{"status":"migrating"}}`
	healthHalted   = `{"data":{"status":"halted","detail":{"message":"ledger newer"}}}`
	healthBare     = `{"data":{"status":"halted"}}`
)

func serveHealth(
	t *testing.T,
	path string,
	bodies ...string,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "h")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	socket := filepath.Join(dir, "s")
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	require.NoError(t, err)
	var served atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		index := min(int(served.Add(1))-1, len(bodies)-1)
		_, _ = w.Write([]byte(bodies[index]))
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	return "unix://" + socket
}

func waitHealth(
	t *testing.T,
	address string,
	version daemon.APIVersion,
) error {
	t.Helper()
	monitor, err := health.NewHealth(address, version, time.Millisecond)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	return monitor.Wait(ctx)
}

func requireOutcome(
	t *testing.T,
	err error,
	wantErr error,
	reason string,
) {
	t.Helper()
	require.ErrorIs(t, err, wantErr)
	if reason != "" {
		require.ErrorContains(t, err, reason)
	}
}

func TestHealthWait(t *testing.T) {
	tests := []struct {
		name       string
		version    daemon.APIVersion
		path       string
		bodies     []string
		wantErr    error
		wantReason string
	}{
		{name: "v0 ok at once", version: daemon.V0, path: "/v0/health", bodies: []string{healthOK}},
		{
			name: "v1 waits through migrating", version: daemon.V1, path: "/v1/health",
			bodies: []string{healthStarting, healthStarting, healthOK},
		},
		{
			name: "halted fails at once", version: daemon.V0, path: "/v0/health",
			bodies: []string{healthHalted}, wantErr: health.ErrHalted, wantReason: "ledger newer",
		},
		{
			name: "halted without detail", version: daemon.V0, path: "/v0/health",
			bodies: []string{healthBare}, wantErr: health.ErrHalted, wantReason: "no reason given",
		},
		{
			name: "wrong version never healthy", version: daemon.V1, path: "/v0/health",
			bodies: []string{healthOK}, wantErr: context.DeadlineExceeded,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := waitHealth(t, serveHealth(t, tc.path, tc.bodies...), tc.version)
			requireOutcome(t, err, tc.wantErr, tc.wantReason)
		})
	}
}

func TestNewHealthRejects(t *testing.T) {
	tests := []struct {
		name    string
		address string
		poll    time.Duration
		wantErr error
	}{
		{name: "tcp", address: "tcp://127.0.0.1:3737", poll: time.Millisecond, wantErr: health.ErrNotUnixAddress},
		{name: "empty socket", address: "unix://", poll: time.Millisecond, wantErr: health.ErrNotUnixAddress},
		{name: "empty address", poll: time.Millisecond, wantErr: health.ErrNotUnixAddress},
		{name: "zero poll", address: "unix:///s", wantErr: health.ErrNoPoll},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := health.NewHealth(tc.address, daemon.V0, tc.poll)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestHealthWaitNoServer(t *testing.T) {
	err := waitHealth(t, "unix://"+filepath.Join(t.TempDir(), "none"), daemon.V0)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func requireCause(
	t *testing.T,
	err error,
	cause error,
) {
	t.Helper()
	if cause == nil {
		return
	}
	require.ErrorIs(t, err, cause)
}

func TestHealthDaemonPID(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    int
		wantErr bool
		cause   error
	}{
		{name: "reported", body: `{"data":{"status":"ok","pid":42}}`, want: 42},
		{name: "not json", body: `<html>`, wantErr: true},
		{name: "no pid", body: healthOK, wantErr: true, cause: health.ErrNoDaemonPID},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			monitor, err := health.NewHealth(serveHealth(t, "/v1/health", tc.body), daemon.V1, time.Millisecond)
			require.NoError(t, err)
			pid, err := monitor.DaemonPID(context.Background())
			require.Equal(t, tc.wantErr, err != nil)
			requireCause(t, err, tc.cause)
			require.Equal(t, tc.want, pid)
		})
	}
}
