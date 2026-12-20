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

type callCase struct {
	name    string
	reply   string
	want    string
	wantErr string
}

func (tc callCase) check(t *testing.T) {
	socket := replyingSocket(t, tc.reply)

	got, err := Call[string](t.Context(), New(socket, time.Minute), http.MethodGet, "/x", nil)

	if tc.wantErr != "" {
		require.ErrorContains(t, err, tc.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.want, got)
}

func replyingSocket(
	t *testing.T,
	reply string,
) string {
	t.Helper()
	return testutil.ServeUnix(t, http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(reply))
	}))
}

func TestCall(t *testing.T) {
	tests := []callCase{
		{name: "an envelope carries its data", reply: `{"success":true,"data":"ok"}`, want: "ok"},
		{name: "a refused envelope returns the daemon's message", reply: `{"success":false,"error":"nope"}`, wantErr: "nope"},
		{name: "a body that is not an envelope is unreadable", reply: `<html>`, wantErr: "unreadable response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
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
