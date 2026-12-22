package request_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func written(
	t *testing.T,
	write func(c *gin.Context),
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
	write(ctx)
	return rec
}

func TestWritersEncodeResults(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name   string
		write  func(c *gin.Context)
		status int
		data   string
	}{
		{"empty raw result is null", func(c *gin.Context) { request.Raw(c, nil, nil) }, http.StatusOK, "null"},
		{"raw result passes through", func(c *gin.Context) { request.Raw(c, json.RawMessage(`[1]`), nil) }, http.StatusOK, `[1]`},
		{"nil locations are an empty list", func(c *gin.Context) { request.Locations(c, nil, nil) }, http.StatusOK, "[]"},
		{"value result", func(c *gin.Context) {
			request.Value(c, domlsp.ServerStatus{State: domlsp.ServerRunning}, nil)
		}, http.StatusOK, `{"state":"running"}`},
		{"error is a failure envelope", func(c *gin.Context) { request.Raw(c, nil, boom) }, http.StatusInternalServerError, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireWritten(t, tt.write, tt.status, tt.data)
		})
	}
}

func requireWritten(
	t *testing.T,
	write func(c *gin.Context),
	status int,
	data string,
) {
	t.Helper()
	rec := written(t, write)
	require.Equal(t, status, rec.Code, rec.Body.String())
	if data == "" {
		require.Contains(t, rec.Body.String(), `"success":false`)
		return
	}
	require.JSONEq(t, `{"success":true,"data":`+data+`}`, rec.Body.String())
}
