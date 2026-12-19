package timing

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/perf"
)

func TestTiming_ConnectionControlsReachThroughTheWrapper(
	t *testing.T,
) {
	ring := perf.New()
	ring.Enable()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Middleware(ring))
	r.GET("/x", func(c *gin.Context) {
		if err := http.NewResponseController(c.Writer).SetReadDeadline(time.Time{}); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Status(http.StatusOK)
	})
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/x", http.NoBody)
	require.NoError(t, err)
	resp, err := srv.Client().Do(req)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	assert.Equal(t, http.StatusOK, resp.StatusCode, string(body))
}
