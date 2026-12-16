package client_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func TestNewEndpoint(t *testing.T) {
	tests := []struct {
		name    string
		address string
		wantURL string
		wantWS  string
	}{
		{name: "unix socket", address: "unix:///tmp/s", wantURL: "http://crowbar.local/v0/x", wantWS: "ws://crowbar.local/v0/x"},
		{name: "http", address: "http://127.0.0.1:9/", wantURL: "http://127.0.0.1:9/v0/x", wantWS: "ws://127.0.0.1:9/v0/x"},
		{name: "https", address: "https://127.0.0.1:9/", wantURL: "https://127.0.0.1:9/v0/x", wantWS: "wss://127.0.0.1:9/v0/x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			endpoint, err := client.NewEndpoint(tc.address)
			require.NoError(t, err)
			require.Equal(t, tc.wantURL, endpoint.URL("/v0/x"))
			require.Equal(t, tc.wantWS, endpoint.WebSocketURL("/v0/x"))
		})
	}
}

func TestNewEndpoint_Unsupported(t *testing.T) {
	for _, address := range []string{"unix://", "tcp://127.0.0.1:1", ""} {
		_, err := client.NewEndpoint(address)
		require.ErrorIs(t, err, client.ErrUnsupportedAddress)
	}
}

func TestEndpoint_HTTPClientDialsTheUnixSocket(t *testing.T) {
	dir, err := os.MkdirTemp("", "e")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	socket := filepath.Join(dir, "s")
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	require.NoError(t, err)
	server := &http.Server{
		ReadHeaderTimeout: time.Second,
		Handler: http.HandlerFunc(func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			_, _ = w.Write([]byte("over the socket"))
		}),
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	endpoint, err := client.NewEndpoint("unix://" + socket)
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, endpoint.URL("/ping"), http.NoBody)
	require.NoError(t, err)
	res, err := endpoint.HTTPClient().Do(req)
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, "over the socket", string(body))
}

func TestEndpointKnowsAUnixSocket(t *testing.T) {
	unix, err := client.NewEndpoint("unix:///tmp/s")
	require.NoError(t, err)
	tcp, err := client.NewEndpoint("http://127.0.0.1:9")
	require.NoError(t, err)
	require.True(t, unix.IsUnix())
	require.False(t, tcp.IsUnix())
	require.True(t, client.IsUnixAddress("unix:///tmp/s"))
	require.False(t, client.IsUnixAddress("https://127.0.0.1:9"))
}
