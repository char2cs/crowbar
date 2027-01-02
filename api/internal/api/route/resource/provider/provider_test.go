package provider_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/provider"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	choices  []domainagent.Provider
	level    string
	manifest bool
	reports  []descriptor.Report
	uploaded []byte
	removed  []string
	saved    []domainagent.ProviderPreference
	err      error
}

func (f *fakeEngine) List(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.choices, f.err
}

func (f *fakeEngine) Models(
	_ string,
) []string {
	return nil
}

func (f *fakeEngine) Choices(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.choices, f.err
}

func (f *fakeEngine) SetChoices(
	_ context.Context,
	prefs []domainagent.ProviderPreference,
) error {
	f.saved = prefs
	return f.err
}

func (f *fakeEngine) DefaultPermissionLevel(
	_ context.Context,
) (
	level string,
	err error,
) {
	return f.level, f.err
}

func (f *fakeEngine) SetDefaultPermissionLevel(
	_ context.Context,
	level string,
) error {
	f.level = level
	return f.err
}

func (f *fakeEngine) ManifestFetch(
	_ context.Context,
) (
	enabled bool,
	err error,
) {
	return f.manifest, f.err
}

func (f *fakeEngine) EnableManifestFetch(
	_ context.Context,
) error {
	f.manifest = true
	return f.err
}

func (f *fakeEngine) DisableManifestFetch(
	_ context.Context,
) error {
	f.manifest = false
	return f.err
}

func (f *fakeEngine) Descriptors(
	_ context.Context,
) (
	reports []descriptor.Report,
	err error,
) {
	return f.reports, f.err
}

func (f *fakeEngine) UploadDescriptor(
	_ context.Context,
	raw []byte,
) (
	id string,
	err error,
) {
	f.uploaded = raw
	return "mine", f.err
}

func (f *fakeEngine) RemoveDescriptor(
	_ context.Context,
	id string,
) error {
	f.removed = append(f.removed, id)
	return f.err
}

func (f *fakeEngine) PlaceSlashCatalog(
	_ context.Context,
	_ string,
	_ string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	return agent.SlashCatalog{}, f.err
}

func (f *fakeEngine) SlashCatalog(
	_ context.Context,
	_ string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	return agent.SlashCatalog{}, f.err
}

func newEngine(
	t *testing.T,
	fake *fakeEngine,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	provider.Register(engine.Group("/v1"), usecase.New(fake, fake, fake, fake, fake, fake, nil))
	return engine
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type routeCase struct {
	name       string
	method     string
	path       string
	body       string
	wantStatus int
}

func TestRegisterMountsProviderRoutes(t *testing.T) {
	tests := []routeCase{
		{name: "list", method: http.MethodGet, path: "/providers", wantStatus: http.StatusOK},
		{name: "replace", method: http.MethodPut, path: "/providers", body: `{"providers":[]}`, wantStatus: http.StatusOK},
		{name: "reports", method: http.MethodGet, path: "/providers/descriptors", wantStatus: http.StatusOK},
		{name: "get level", method: http.MethodGet, path: "/providers/permission-level", wantStatus: http.StatusOK},
		{name: "put level", method: http.MethodPut, path: "/providers/permission-level", body: `{"level":"ask"}`, wantStatus: http.StatusOK},
		{name: "get manifest", method: http.MethodGet, path: "/providers/model-manifest-fetch", wantStatus: http.StatusOK},
		{name: "put manifest", method: http.MethodPut, path: "/providers/model-manifest-fetch", body: `{"enabled":true}`, wantStatus: http.StatusOK},
		{name: "remove descriptor", method: http.MethodDelete, path: "/providers/descriptors/mine", wantStatus: http.StatusOK},
		{name: "delete is not served", method: http.MethodDelete, path: "/providers", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, &fakeEngine{}), tt.method, tt.path, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
