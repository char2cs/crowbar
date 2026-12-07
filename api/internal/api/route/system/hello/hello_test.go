package hello_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/system/hello"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
)

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	hello.New().Register(router)
	router.GET("/v1/other", func(c *gin.Context) { c.String(http.StatusOK, "other") })
	return router
}

func serve(
	t *testing.T,
	method string,
	target string,
) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	newRouter().ServeHTTP(rec, req)
	return rec
}

func TestHelloAnswers(t *testing.T) {
	tests := []struct {
		name   string
		target string
		status int
		body   string
	}{
		{
			name:   "intersects features",
			target: "/v1/hello?client-revision=1&features=pane-modal,unknown",
			status: http.StatusOK,
			body: `{"success":true,"data":{"engine-version":"` + metadata.GetVersion() +
				`","api-revision":1,"features":["pane-modal"],"wit-worlds":["crowbar:extension@1.0.0"],"min-client-revision":1}}`,
		},
		{
			name:   "no features sent",
			target: "/v1/hello?client-revision=7",
			status: http.StatusOK,
			body: `{"success":true,"data":{"engine-version":"` + metadata.GetVersion() +
				`","api-revision":1,"features":[],"wit-worlds":["crowbar:extension@1.0.0"],"min-client-revision":1}}`,
		},
		{
			name:   "both features",
			target: "/v1/hello?client-revision=1&features=constraints,%20pane-modal",
			status: http.StatusOK,
			body: `{"success":true,"data":{"engine-version":"` + metadata.GetVersion() +
				`","api-revision":1,"features":["pane-modal","constraints"],"wit-worlds":["crowbar:extension@1.0.0"],"min-client-revision":1}}`,
		},
		{
			name:   "below minimum",
			target: "/v1/hello?client-revision=0",
			status: http.StatusUpgradeRequired,
			body:   `{"success":false,"error":"Update Crowbar on this host"}`,
		},
		{
			name:   "missing revision",
			target: "/v1/hello",
			status: http.StatusBadRequest,
			body:   `{"success":false,"error":"client-revision must be a non-negative integer","code":"invalid_argument"}`,
		},
		{
			name:   "negative revision",
			target: "/v1/hello?client-revision=-1",
			status: http.StatusBadRequest,
			body:   `{"success":false,"error":"client-revision must be a non-negative integer","code":"invalid_argument"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, http.MethodGet, tc.target)

			assert.Equal(t, tc.status, rec.Code)
			assert.JSONEq(t, tc.body, rec.Body.String())
		})
	}
}

func TestOtherRoutesNeedNoHello(t *testing.T) {
	rec := serve(t, http.MethodGet, "/v1/other")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "other", rec.Body.String())
}

func TestRegisterRefusesLegacyPaths(t *testing.T) {
	rec := serve(t, http.MethodPut, "/v0/projects")

	assert.Equal(t, http.StatusUpgradeRequired, rec.Code)
}
