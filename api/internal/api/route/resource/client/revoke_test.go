package client_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

type revokeCase struct {
	name           string
	revokeErr      error
	wantStatus     int
	wantBody       string
	wantDisconnect []string
}

func TestRevokeAnswers(t *testing.T) {
	boom := errors.New("boom")
	tests := []revokeCase{
		{
			name:           "revoke succeeds and disconnects the client",
			wantStatus:     http.StatusOK,
			wantBody:       `{"revoked":true}`,
			wantDisconnect: []string{"client-1"},
		},
		{
			name:       "unknown client is not found and keeps streams",
			revokeErr:  pairing.ErrClientNotFound,
			wantStatus: http.StatusNotFound,
			wantBody:   "client not found",
		},
		{
			name:       "other failures are internal and keep streams",
			revokeErr:  boom,
			wantStatus: http.StatusInternalServerError,
			wantBody:   "boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRevoke(t, tt)
		})
	}
}

func checkRevoke(
	t *testing.T,
	tt revokeCase,
) {
	t.Helper()
	roster := &fakeRoster{revokeErr: tt.revokeErr}
	streams := &fakeStreams{}
	engine := newEngine(func(rg *gin.RouterGroup) {
		client.Register(rg, roster, streams, epochNow)
	})

	rec := serve(t, engine, http.MethodDelete, "/clients/client-1")

	require.Equal(t, tt.wantStatus, rec.Code)
	require.Contains(t, rec.Body.String(), tt.wantBody)
	require.Equal(t, []string{"client-1"}, roster.revoked)
	require.Equal(t, tt.wantDisconnect, streams.disconnected)
}

func TestRevokeStampsTheClockTime(t *testing.T) {
	roster := &fakeRoster{}
	engine := newEngine(func(rg *gin.RouterGroup) {
		client.Register(rg, roster, &fakeStreams{}, epochNow)
	})

	rec := serve(t, engine, http.MethodDelete, "/clients/client-1")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, []time.Time{epochNow()}, roster.revokedAt)
}
