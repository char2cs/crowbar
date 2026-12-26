package request_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
)

func bindStatus[Req any](
	t *testing.T,
	body string,
) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/threads/:id", func(c *gin.Context) {
		if _, ok := request.Bind[Req](c); ok {
			c.Status(http.StatusOK)
		}
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/threads/t1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec.Code
}

func TestBindRejectsMalformedBodies(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"truncated json", `{"path":`, http.StatusBadRequest},
		{"wrong json type", `"a.go"`, http.StatusBadRequest},
		{"valid body binds", `{"path":"a.go"}`, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, bindStatus[request.Path](t, tt.body))
		})
	}
}

func TestThreadIDReadsTheMountedParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	var got string
	engine.GET("/threads/:id", func(c *gin.Context) {
		got = request.ThreadID(c)
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/threads/t1", nil)
	engine.ServeHTTP(httptest.NewRecorder(), req)
	require.Equal(t, "t1", got)
}
