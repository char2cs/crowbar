package transport

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestCall(t *testing.T) {
	tests := []struct {
		name    string
		reply   string
		want    string
		wantErr string
	}{
		{name: "an envelope carries its data", reply: `{"success":true,"data":"ok"}`, want: "ok"},
		{name: "a refused envelope returns the daemon's message", reply: `{"success":false,"error":"nope"}`, wantErr: "nope"},
		{name: "a body that is not an envelope is unreadable", reply: `<html>`, wantErr: "unreadable response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			socket := testutil.ServeUnix(t, http.HandlerFunc(func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				_, _ = w.Write([]byte(tt.reply))
			}))

			got, err := Call[string](t.Context(), New(socket, time.Minute), http.MethodGet, "/x", nil)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCall_ReportsAnUnansweringDaemonAsUnreachable(t *testing.T) {
	release := make(chan struct{})
	socket := testutil.ServeUnix(t, http.HandlerFunc(func(
		_ http.ResponseWriter,
		_ *http.Request,
	) {
		<-release
	}))
	t.Cleanup(func() { close(release) })

	_, err := Call[client.Envelope[any]](t.Context(), New(socket, 50*time.Millisecond), http.MethodGet, "/x", nil)

	require.ErrorIs(t, err, ErrUnreachable)
}
