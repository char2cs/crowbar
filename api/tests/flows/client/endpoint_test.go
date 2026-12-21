package client_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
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

func TestEndpointPinnedTrustsOnlyTheGivenCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	other := newOtherTLSServer(t)
	tests := []struct {
		name        string
		cert        []byte
		missing     bool
		unpinned    bool
		wantMessage string
		wantErr     bool
		wantStatus  int
	}{
		{name: "the server certificate", cert: pemOf(server), wantStatus: http.StatusNoContent},
		{name: "another certificate", cert: pemOf(other), wantErr: true},
		{name: "no certificate at all", cert: []byte("not pem"), wantErr: true},
		{name: "an unreadable certificate file", missing: true, wantErr: true, wantMessage: "pin certificate: "},
		{name: "no pinned file", unpinned: true, wantErr: true, wantMessage: "needs a pinned certificate"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "cert.pem")
			if !tc.missing {
				require.NoError(t, os.WriteFile(file, tc.cert, 0o600))
			}
			if tc.unpinned {
				file = ""
			}
			endpoint, err := client.NewEndpoint(server.URL)
			require.NoError(t, err)
			pinned := endpoint.Pinned(file)
			status, err := statusOf(t, pinned)
			if tc.wantMessage != "" {
				require.ErrorContains(t, err, tc.wantMessage)
			}
			require.Equal(t, tc.wantStatus, status)
			require.Equal(t, tc.wantErr, err != nil)
		})
	}
}

func statusOf(
	t *testing.T,
	endpoint client.Endpoint,
) (
	status int,
	err error,
) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endpoint.URL("/"), http.NoBody)
	require.NoError(t, err)
	res, err := endpoint.HTTPClient().Do(req)
	if err != nil {
		return 0, err
	}
	return res.StatusCode, res.Body.Close()
}

func pemOf(
	server *httptest.Server,
) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
}

func newOtherTLSServer(
	t *testing.T,
) *httptest.Server {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "other"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)
	other := httptest.NewUnstartedServer(http.NotFoundHandler())
	other.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	other.StartTLS()
	t.Cleanup(other.Close)
	return other
}
