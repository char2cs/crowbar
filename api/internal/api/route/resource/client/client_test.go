package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type fakeRoster struct {
	listed    []domainclient.Client
	listErr   error
	revokeErr error
	revoked   []string
	revokedAt []time.Time
}

func (f *fakeRoster) List(
	_ context.Context,
) (
	[]domainclient.Client,
	error,
) {
	return f.listed, f.listErr
}

func (f *fakeRoster) Revoke(
	_ context.Context,
	id string,
	at time.Time,
) error {
	f.revoked = append(f.revoked, id)
	f.revokedAt = append(f.revokedAt, at)
	return f.revokeErr
}

type fakeStreams struct {
	disconnected []string
}

func (f *fakeStreams) Disconnect(
	clientID string,
) {
	f.disconnected = append(f.disconnected, clientID)
}

func newEngine(register func(rg *gin.RouterGroup)) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	register(engine.Group("/v1"))
	return engine
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func epochNow() time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
}

type routeCase struct {
	name       string
	method     string
	path       string
	wantStatus int
}

func TestRegisterMountsClientRoutes(t *testing.T) {
	tests := []routeCase{
		{name: "list is served", method: http.MethodGet, path: "/clients", wantStatus: http.StatusOK},
		{name: "revoke is served", method: http.MethodDelete, path: "/clients/client-1", wantStatus: http.StatusOK},
		{name: "revoke without an id is not served", method: http.MethodDelete, path: "/clients", wantStatus: http.StatusNotFound},
		{name: "mint is not served here", method: http.MethodPost, path: "/clients", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRoute(t, tt)
		})
	}
}

func checkRoute(
	t *testing.T,
	tt routeCase,
) {
	t.Helper()
	roster := &fakeRoster{}
	engine := newEngine(func(rg *gin.RouterGroup) {
		client.Register(rg, roster, &fakeStreams{}, epochNow)
	})

	rec := serve(t, engine, tt.method, tt.path)

	require.Equal(t, tt.wantStatus, rec.Code)
}
