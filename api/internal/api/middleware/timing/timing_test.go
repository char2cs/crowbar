package timing

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/perf"
)

func newTimingRouter(
	ring *perf.Ring,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Middleware(ring))
	r.GET("/v0/workspaces/:wsId/review/files", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})
	return r
}

func TestTiming_RecordsRouteTemplateNotConcretePath(
	t *testing.T,
) {
	ring := perf.New()
	ring.Enable()

	r := newTimingRouter(ring)
	for _, ws := range []string{"ws-a", "ws-b"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v0/workspaces/"+ws+"/review/files", http.NoBody)
		r.ServeHTTP(httptest.NewRecorder(), req)
	}

	samples := ring.Snapshot()
	assert.Len(t, samples, 2)
	for _, s := range samples {
		assert.Equal(t, "http.GET /v0/workspaces/:wsId/review/files", s.Name)
	}
}

func TestTiming_RecordsNothingWhenDisabled(
	t *testing.T,
) {
	ring := perf.New()

	r := newTimingRouter(ring)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v0/workspaces/ws-a/review/files", http.NoBody)
	r.ServeHTTP(httptest.NewRecorder(), req)

	assert.Empty(t, ring.Snapshot())
}

func TestTiming_RecordsUnmatchedRoutesUnderOneBucket(
	t *testing.T,
) {
	ring := perf.New()
	ring.Enable()

	r := newTimingRouter(ring)
	for _, path := range []string{"/nope", "/also-nope"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
	}

	samples := ring.Snapshot()
	assert.Len(t, samples, 2)
	for _, s := range samples {
		assert.Equal(t, "http.GET unmatched", s.Name)
	}
}

func TestTiming_EmitsServerTimingHeaderOnTheWire(
	t *testing.T,
) {
	ring := perf.New()
	ring.Enable()

	r := newTimingRouter(ring)
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v0/workspaces/ws-a/review/files", http.NoBody)
	r.ServeHTTP(rec, req)

	assert.Contains(t, rec.Result().Header.Get("Server-Timing"), "total;dur=")
}

func TestTiming_OmitsServerTimingHeaderWhenDisabled(
	t *testing.T,
) {
	ring := perf.New()

	r := newTimingRouter(ring)
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v0/workspaces/ws-a/review/files", http.NoBody)
	r.ServeHTTP(rec, req)

	assert.Empty(t, rec.Result().Header.Get("Server-Timing"))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "ok", rec.Body.String())
}
