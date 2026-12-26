package pprof_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMountRoutesEveryProfile(t *testing.T) {
	tests := []struct {
		path     string
		wantType string
	}{
		{path: "/debug/pprof/cmdline", wantType: "text/plain; charset=utf-8"},
		{path: "/debug/pprof/symbol", wantType: "text/plain; charset=utf-8"},
		{path: "/debug/pprof/trace?seconds=0.01", wantType: "application/octet-stream"},
		{path: "/debug/pprof/goroutine?debug=1", wantType: "text/plain; charset=utf-8"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			newEngine().ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantType, rec.Header().Get("Content-Type"))
		})
	}
}
