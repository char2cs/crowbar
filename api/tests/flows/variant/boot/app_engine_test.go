package boot_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
)

func servedSocket(
	t *testing.T,
	body string,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "e")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	socket := filepath.Join(dir, "s.sock")
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", filepath.Join(dir, "s.hook"))
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(body))
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	return socket
}

func TestAppEngineWaitsForTheDaemonTheAppStarted(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr error
		wantPID int
	}{
		{name: "healthy", body: `{"data":{"status":"ok","pid":77}}`, wantPID: 77},
		{name: "healthy without a pid", body: `{"data":{"status":"ok"}}`, wantErr: health.ErrNoDaemonPID},
		{name: "never ready", body: `{"data":{"status":"migrating"}}`, wantErr: context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := &stubApp{}
			appBoot := boot.NewAppBoot(app.launch)
			spec := pathsSpec(t, `{"socket":"`+servedSocket(t, tc.body)+`"}`)
			spec.Timeouts.Health = 200 * time.Millisecond
			started, err := appBoot.Start(context.Background(), spec)
			require.NoError(t, err)
			require.ErrorIs(t, started.WaitHealthy(context.Background()), tc.wantErr)
			require.Equal(t, tc.wantPID, started.PID())
			require.NoError(t, started.Stop(context.Background()))
			require.Equal(t, 1, app.stops)
		})
	}
}
