package console_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/console"
	"github.com/char2cs/crowbar/api/internal/core/logring"
)

func TestServe_BadParametersAreRefused(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "unknown level", query: "?level=loud"},
		{name: "negative since", query: "?since=-1"},
		{name: "non-numeric since", query: "?since=x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			console.Register(r.Group("/"), logring.New())
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, logsPath+tt.query, nil))

			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}

func TestServe_NotAWebSocketIsNotUpgraded(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	console.Register(r.Group("/"), logring.New())
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, logsPath, nil))

	assert.NotEqual(t, http.StatusSwitchingProtocols, rec.Code)
}

func TestServe_ForeignOriginIsRefused(t *testing.T) {
	srv := server(t, logring.New())

	_, resp, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+logsPath,
		http.Header{"Origin": {"https://evil.example"}},
	)

	require.Error(t, err)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}
