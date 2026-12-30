package installation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/extension/internal/installation"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
)

type fakeInstalls struct {
	notice       string
	views        []extensionview.View
	installed    extensionview.View
	err          error
	installPaths []string
	uninstalled  []string
	accepted     []string
	reviewed     []string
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
	reviewed string,
) (
	extensionview.View,
	error,
) {
	f.reviewed = append(f.reviewed, reviewed)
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
	return f.notice, f.err
}

type rig struct {
	installs *fakeInstalls
}

func newRig() *rig {
	return &rig{installs: &fakeInstalls{}}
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
	installation.Register(engine.Group("/v1"), r.installs)
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestInstallAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantBody   string
		wantPaths  []string
	}{
		{
			name:       "installed extension arrives off",
			body:       `{"path":"/tmp/quiver.crowbarext"}`,
			wantStatus: http.StatusCreated,
			wantBody:   `"id":"quiver","desired":"off"`,
			wantPaths:  []string{"/tmp/quiver.crowbarext"},
		},
		{
			name:       "relative path is refused",
			body:       `{"path":"quiver.crowbarext"}`,
			err:        extensioninstall.ErrPathNotAbsolute,
			wantStatus: http.StatusBadRequest,
			wantBody:   "must be absolute",
			wantPaths:  []string{"quiver.crowbarext"},
		},
		{
			name:       "malformed body is invalid",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "must be {path}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.installs.installed = extensionview.View{ID: "quiver", Desired: "off", State: "off"}
			r.installs.err = tt.err

			rec := r.serve(t, http.MethodPost, "/extensions", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantPaths, r.installs.installPaths)
		})
	}
}
