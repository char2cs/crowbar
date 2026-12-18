package reconnect_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/reconnect"
)

func acceptAndClose(
	upgrader websocket.Upgrader,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = conn.Close()
		}
	}
}

func TestReconnector(t *testing.T) {
	upgrader := websocket.Upgrader{}
	tests := []struct {
		name      string
		handler   http.HandlerFunc
		transport *scriptedTransport
		wantErr   bool
	}{
		{
			name:      "opens and closes the stream",
			handler:   acceptAndClose(upgrader),
			transport: &scriptedTransport{status: http.StatusOK},
		},
		{
			name:      "an unresolvable route fails",
			handler:   double.WriteBody(""),
			transport: &scriptedTransport{status: http.StatusOK, resolveErr: double.ErrScripted},
			wantErr:   true,
		},
		{
			name:      "a refused upgrade fails",
			handler:   double.RefuseWith(http.StatusForbidden, "no"),
			transport: &scriptedTransport{status: http.StatusOK},
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			t.Cleanup(server.Close)
			endpoint, err := client.NewEndpoint(server.URL)
			require.NoError(t, err)
			reconnect := reconnect.Reconnector(tt.transport, endpoint, filepath.Join(t.TempDir(), "capture.jsonl"))

			err = reconnect(t.Context())

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, []string{"stream.open"}, tt.transport.resolved)
		})
	}
}
