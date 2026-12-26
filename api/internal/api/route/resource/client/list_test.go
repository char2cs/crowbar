package client_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type listCase struct {
	name       string
	listed     []domainclient.Client
	listErr    error
	wantStatus int
	wantBody   string
	wantHidden string
}

func TestListAnswers(t *testing.T) {
	boom := errors.New("boom")
	paired := epochNow()
	tests := []listCase{
		{
			name: "lists paired clients without their token hash",
			listed: []domainclient.Client{
				{ID: "client-1", TokenHash: "secret", Name: "laptop", PairedAt: paired, LastSeen: paired},
			},
			wantStatus: http.StatusOK,
			wantBody:   `"id":"client-1","name":"laptop"`,
			wantHidden: "secret",
		},
		{
			name:       "lookup failure is internal",
			listErr:    boom,
			wantStatus: http.StatusInternalServerError,
			wantBody:   "boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkList(t, tt)
		})
	}
}

func checkList(
	t *testing.T,
	tt listCase,
) {
	t.Helper()
	roster := &fakeRoster{listed: tt.listed, listErr: tt.listErr}
	engine := newEngine(func(rg *gin.RouterGroup) {
		client.Register(rg, roster, &fakeStreams{}, epochNow)
	})

	rec := serve(t, engine, http.MethodGet, "/clients")

	require.Equal(t, tt.wantStatus, rec.Code)
	require.Contains(t, rec.Body.String(), tt.wantBody)
	if tt.wantHidden != "" {
		require.NotContains(t, rec.Body.String(), tt.wantHidden)
	}
}
