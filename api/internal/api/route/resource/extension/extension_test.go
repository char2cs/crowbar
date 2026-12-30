package extension_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/extension"
	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type fakeInstalls struct {
	views        []extensionview.View
	installed    extensionview.View
	err          error
	installPaths []string
	uninstalled  []string
	accepted     []string
}

func (f *fakeInstalls) List(
	_ context.Context,
) (
	[]extensionview.View,
	error,
) {
	return f.views, f.err
}

func (f *fakeInstalls) Install(
	_ context.Context,
	path string,
) (
	extensionview.View,
	error,
) {
	f.installPaths = append(f.installPaths, path)
	return f.installed, f.err
}

func (f *fakeInstalls) Accept(
	_ context.Context,
	id string,
	client string,
	_ string,
) (
	extensionview.View,
	error,
) {
	f.accepted = append(f.accepted, id+" by "+client)
	return f.installed, f.err
}

func (f *fakeInstalls) Uninstall(
	_ context.Context,
	id string,
) (
	string,
	error,
) {
	f.uninstalled = append(f.uninstalled, id)
	return "", f.err
}

type fakePower struct {
	err       error
	enabled   []string
	clients   []string
	disabled  []string
	restarted []string
	reviewed  []string
}

func (f *fakePower) Enable(
	_ context.Context,
	id string,
	client string,
	reviewed string,
) error {
	f.reviewed = append(f.reviewed, reviewed)
	f.clients = append(f.clients, client)
	f.enabled = append(f.enabled, id)
	return f.err
}

func (f *fakePower) Disable(
	_ context.Context,
	id string,
) error {
	f.disabled = append(f.disabled, id)
	return f.err
}

func (f *fakePower) Restart(
	id string,
) error {
	f.restarted = append(f.restarted, id)
	return f.err
}

type fakeReader struct {
	snapshot contributioncatalog.Catalog
	safeMode extensionview.SafeModeView
}

func (f fakeReader) Contributions() contributioncatalog.Catalog {
	return f.snapshot
}

func (f fakeReader) SafeMode() extensionview.SafeModeView {
	return f.safeMode
}

func (f fakeReader) Catalogue() registry.Catalogue {
	return registry.Catalogue{}
}

type rig struct {
	installs *fakeInstalls
	power    *fakePower
	reader   fakeReader
	paired   *paired.Client
}

func newRig() *rig {
	return &rig{installs: &fakeInstalls{}, power: &fakePower{}}
}

func (r *rig) serve(
	t *testing.T,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	group := engine.Group("/v1")
	group.Use(func(c *gin.Context) {
		if r.paired != nil {
			c.Request = c.Request.WithContext(paired.With(c.Request.Context(), *r.paired))
		}
		c.Next()
	})
	extension.Register(group, r.installs, r.power, r.reader)
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterMountsEveryRoute(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/extensions"},
		{http.MethodPost, "/extensions"},
		{http.MethodGet, "/extensions/contributions"},
		{http.MethodDelete, "/extensions/git"},
		{http.MethodPost, "/extensions/git/enable"},
		{http.MethodPost, "/extensions/git/disable"},
		{http.MethodPost, "/extensions/git/restart"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := newRig().serve(t, tt.method, tt.path, `{"path":"/p"}`)

			require.NotEqual(t, http.StatusNotFound, rec.Code)
			require.NotEqual(t, http.StatusMethodNotAllowed, rec.Code)
		})
	}
}
