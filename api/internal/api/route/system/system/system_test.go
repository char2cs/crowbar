package system_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/system/system"
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

func TestRegister_Mounts(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "browse", method: http.MethodGet, path: "/v1/system/browse", want: http.StatusOK},
		{name: "perf", method: http.MethodGet, path: "/v1/system/perf", want: http.StatusOK},
		{name: "prerequisites is gone", method: http.MethodGet, path: "/v1/system/prerequisites/git", want: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			system.Register(r.Group("/v1"), perf.New())
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil))

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
