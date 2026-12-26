package limiter_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair/internal/limiter"
)

const (
	redeemLimit  = 5
	redeemWindow = time.Minute
)

type clock struct {
	now time.Time
}

func (c *clock) Now() time.Time {
	return c.now
}

type step struct {
	remote  string
	advance time.Duration
	want    int
}

func runRedeemSteps(
	t *testing.T,
	steps []step,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	clk := &clock{now: time.Unix(1_700_000_000, 0)}
	gate := limiter.New(redeemLimit, redeemWindow, clk.Now)
	engine := gin.New()
	engine.POST("/pair", gate.Handle, func(c *gin.Context) {
		c.Status(http.StatusUnauthorized)
	})
	for i, s := range steps {
		clk.now = clk.now.Add(s.advance)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/pair", strings.NewReader(`{}`))
		req.RemoteAddr = s.remote
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		require.Equal(t, s.want, rec.Code, "request %d", i)
	}
}

func TestRedeemLimiterRefusesAfterFiveRedeemsPerMinute(t *testing.T) {
	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "sixth redeem from one source is refused",
			steps: []step{
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 429},
			},
		},
		{
			name: "budget returns once the window has passed",
			steps: []step{
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 429},
				{remote: "192.0.2.1:1", advance: time.Minute + time.Second, want: 401},
			},
		},
		{
			name: "sources keep separate budgets",
			steps: []step{
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 401},
				{remote: "192.0.2.1:1", want: 429},
				{remote: "192.0.2.2:1", want: 401},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runRedeemSteps(t, tt.steps)
		})
	}
}
