package hello_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/system/hello"
)

func TestRejectLegacy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name   string
		method string
	}{
		{name: "get", method: http.MethodGet},
		{name: "post", method: http.MethodPost},
		{name: "delete", method: http.MethodDelete},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Any("/v0/*path", hello.RejectLegacy)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, "/v0/projects", nil))

			assert.Equal(t, http.StatusUpgradeRequired, rec.Code)
			assert.JSONEq(t, `{"success":false,"error":"Update Crowbar on this host"}`, rec.Body.String())
		})
	}
}
