package pprof_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/pprof"
)

func newEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	pprof.Mount(engine)
	return engine
}

func TestMountServesPprofOnlyOverTheLocalSocket(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		tlsState   *tls.ConnectionState
		wantStatus int
		wantBody   string
	}{
		{
			name:       "index lists the profiles",
			method:     http.MethodGet,
			path:       "/debug/pprof/",
			wantStatus: http.StatusOK,
			wantBody:   "goroutine",
		},
		{
			name:       "post is served as well",
			method:     http.MethodPost,
			path:       "/debug/pprof/",
			wantStatus: http.StatusOK,
			wantBody:   "goroutine",
		},
		{
			name:       "tls is refused",
			method:     http.MethodGet,
			path:       "/debug/pprof/",
			tlsState:   &tls.ConnectionState{},
			wantStatus: http.StatusForbidden,
			wantBody:   "pprof is only served over the local socket",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			req.TLS = tt.tlsState
			rec := httptest.NewRecorder()

			newEngine().ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
