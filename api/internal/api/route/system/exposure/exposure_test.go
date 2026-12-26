package exposure_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/exposure"
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

type fakeAccess struct {
	st         coreexposure.Status
	enableErr  error
	disableErr error
	enabledTo  string
	disables   int
}

func (f *fakeAccess) Status() coreexposure.Status { return f.st }

func (f *fakeAccess) Enable(
	address string,
) (
	coreexposure.Status,
	error,
) {
	f.enabledTo = address
	if f.enableErr != nil {
		return f.st, f.enableErr
	}
	f.st.Enabled, f.st.Address = true, address
	return f.st, nil
}

func (f *fakeAccess) Disable() (
	coreexposure.Status,
	error,
) {
	f.disables++
	if f.disableErr != nil {
		return f.st, f.disableErr
	}
	f.st.Enabled = false
	return f.st, nil
}

func newEngine(
	access exposure.Access,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	exposure.Register(engine.Group("/v1"), access)
	return engine
}

func newRequest(
	t *testing.T,
	method string,
	body string,
) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1/access", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func serve(
	engine *gin.Engine,
	req *http.Request,
) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterMountsAccessRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		tlsState   *tls.ConnectionState
		wantStatus int
	}{
		{name: "get is served", method: http.MethodGet, wantStatus: http.StatusOK},
		{name: "put is served", method: http.MethodPut, body: `{"enabled":false}`, wantStatus: http.StatusOK},
		{name: "put over tls is refused", method: http.MethodPut, body: `{"enabled":false}`, tlsState: &tls.ConnectionState{}, wantStatus: http.StatusForbidden},
		{name: "post is not routed", method: http.MethodPost, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newRequest(t, tt.method, tt.body)
			req.TLS = tt.tlsState

			rec := serve(newEngine(&fakeAccess{}), req)

			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
