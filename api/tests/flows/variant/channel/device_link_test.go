package channel

import (
	"context"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func TestDeviceLinkTo(t *testing.T) {
	certFile := certOf(t, httptest.NewTLSServer(http.NotFoundHandler()))
	tests := []struct {
		name    string
		url     string
		wantNil bool
		wantErr bool
	}{
		{name: "no device listener", url: "", wantNil: true},
		{name: "https listener", url: "https://127.0.0.1:9"},
		{name: "unsupported scheme", url: "tcp://127.0.0.1:9", wantNil: true, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			link, err := DeviceLinkTo(tc.url, certFile)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantNil, link == nil)
		})
	}
}

func TestDeviceLinkSendsOverTLSWithTheCallersCredential(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, r.Header.Get("Authorization"))
	}))
	link, err := DeviceLinkTo(server.URL, certOf(t, server))
	require.NoError(t, err)

	response, err := link.Do(context.Background(), binding.Request{
		Method: http.MethodPost,
		Path:   "/v1/permissions",
		Header: http.Header{"Authorization": {"Bearer runner"}},
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, response.Status)
	require.Equal(t, "Bearer runner", string(response.Body))
	_, err = link.ReadUntil(context.Background(), "x", time.Now())
	require.ErrorIs(t, err, ErrDeviceNoStream)
	_, err = link.Read(context.Background(), time.Now())
	require.ErrorIs(t, err, ErrDeviceNoStream)
}

func certOf(
	t *testing.T,
	server *httptest.Server,
) string {
	t.Helper()
	t.Cleanup(server.Close)
	name := filepath.Join(t.TempDir(), "cert.pem")
	block := &pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}
	require.NoError(t, os.WriteFile(name, pem.EncodeToMemory(block), 0o600))
	return name
}
