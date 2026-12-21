package testutil

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func ShortSocket(
	tb testing.TB,
) string {
	tb.Helper()
	dir, err := os.MkdirTemp("", "cb")
	if err != nil {
		tb.Fatalf("short socket: %v", err)
	}
	tb.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			tb.Errorf("short socket: remove %s: %v", dir, err)
		}
	})
	return filepath.Join(dir, "s.sock")
}

func UnixClient(
	tb testing.TB,
	sock string,
) *http.Client {
	tb.Helper()
	transport := &http.Transport{DialContext: unixDialer(sock)}
	tb.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport}
}

func unixDialer(
	sock string,
) func(
	ctx context.Context,
	network string,
	addr string,
) (
	net.Conn,
	error,
) {
	return func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}
}

func ServeUnix(
	tb testing.TB,
	handler http.Handler,
) string {
	tb.Helper()
	sock := ShortSocket(tb)
	listener, err := (&net.ListenConfig{}).Listen(tb.Context(), "unix", sock)
	if err != nil {
		tb.Fatalf("serve unix: listen: %v", err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()
	tb.Cleanup(server.Close)
	return sock
}
