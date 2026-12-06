package trace_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/trace"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func serve(
	t *testing.T,
	header string,
) (
	inContext string,
	echoed string,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(trace.Middleware())
	r.GET("/v1/x", func(c *gin.Context) {
		id, ok := trace.FromContext(c.Request.Context())
		require.True(t, ok)
		inContext = id.String()
		c.Status(http.StatusNoContent)
	})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/x", nil)
	if header != "" {
		req.Header.Set(trace.Header, header)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return inContext, w.Header().Get(trace.Header)
}

func TestMiddleware_KeepsValidID(t *testing.T) {
	for _, id := range []string{"4bf92f3577b34da6", "t1", "a-b_c.d", strings.Repeat("a", 64)} {
		t.Run(id, func(t *testing.T) {
			inContext, echoed := serve(t, id)
			assert.Equal(t, id, inContext)
			assert.Equal(t, id, echoed)
		})
	}
}

func TestMiddleware_ReplacesMissingOrMalformed(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{"missing", ""},
		{"space", "a b"},
		{"semicolon", "a;b"},
		{"non-ascii", "idé"},
		{"too long", strings.Repeat("a", 65)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inContext, echoed := serve(t, tc.header)
			assert.NotEmpty(t, inContext)
			assert.NotEqual(t, tc.header, inContext)
			assert.Equal(t, inContext, echoed)
		})
	}
}

func TestMiddleware_MintsDistinctIDs(t *testing.T) {
	first, _ := serve(t, "")
	second, _ := serve(t, "")
	assert.NotEqual(t, first, second)
}

func TestFromContext(t *testing.T) {
	tests := []struct {
		name string
		ctx  func() context.Context
		want domain.TraceID
		ok   bool
	}{
		{"stored", func() context.Context { return trace.WithTraceID(context.Background(), "abc") }, "abc", true},
		{"absent", context.Background, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := trace.FromContext(tc.ctx())
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.ok, ok)
		})
	}
}
