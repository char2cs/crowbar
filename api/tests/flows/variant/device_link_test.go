package variant

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func TestDeviceLinkTo(t *testing.T) {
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
			link, err := deviceLinkTo(tc.url)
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
	t.Cleanup(server.Close)
	link, err := deviceLinkTo(server.URL)
	require.NoError(t, err)

	response, err := link.Do(context.Background(), binding.Request{
		Method: http.MethodPost,
		Path:   "/v1/permissions",
		Header: http.Header{"Authorization": {"Bearer runner"}},
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, response.Status)
	require.Equal(t, "Bearer runner", string(response.Body))
	require.NoError(t, link.Reopen(context.Background()))
	_, err = link.ReadUntil(context.Background(), "x", time.Now())
	require.ErrorIs(t, err, ErrDeviceNoStream)
	_, err = link.Read(context.Background(), time.Now())
	require.ErrorIs(t, err, ErrDeviceNoStream)
}
