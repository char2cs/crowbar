package manifest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/provider/internal/manifest"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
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
	_ string,
) error {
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
	cases := usecase.New(fake, fake, fake, fake, fake, fake, nil)
	manifest.Register(engine.Group("/v1"), cases.Manifest)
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

type manifestCase struct {
	name        string
	method      string
	body        string
	fake        *fakeEngine
	wantStatus  int
	wantBody    string
	wantEnabled bool
}

func TestManifestReadsAndSwitches(t *testing.T) {
	tests := []manifestCase{
		{name: "get serves the switch", method: http.MethodGet, fake: &fakeEngine{manifest: true}, wantStatus: http.StatusOK, wantBody: `"enabled":true`, wantEnabled: true},
		{name: "get failure is reported", method: http.MethodGet, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed"},
		{name: "put true enables", method: http.MethodPut, body: `{"enabled":true}`, fake: &fakeEngine{}, wantStatus: http.StatusOK, wantBody: `"enabled":true`, wantEnabled: true},
		{name: "put false disables", method: http.MethodPut, body: `{"enabled":false}`, fake: &fakeEngine{manifest: true}, wantStatus: http.StatusOK, wantBody: `"enabled":false`},
		{name: "put malformed body is refused", method: http.MethodPut, body: `{`, fake: &fakeEngine{}, wantStatus: http.StatusBadRequest},
		{name: "put failure is reported", method: http.MethodPut, body: `{"enabled":true}`, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed", wantEnabled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), tt.method, "/providers/model-manifest-fetch", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantEnabled, tt.fake.manifest)
		})
	}
}
