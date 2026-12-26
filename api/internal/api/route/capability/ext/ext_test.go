package ext_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
)

type fakeFiles struct {
	file extuiview.File
	err  error
	id   extension.ID
	rel  string
}

func (f *fakeFiles) File(
	id extension.ID,
	rel string,
) (
	extuiview.File,
	error,
) {
	f.id = id
	f.rel = rel
	return f.file, f.err
}

type fakeActions struct {
	result extuiview.ActionResult
	err    error
	got    extuiview.ActionRequest
	calls  int
}

func (f *fakeActions) Action(
	_ context.Context,
	req extuiview.ActionRequest,
) (
	extuiview.ActionResult,
	error,
) {
	f.got = req
	f.calls++
	return f.result, f.err
}

type fakeStatuses struct {
	status ext.Status
	err    error
	id     extension.ID
}

func (f *fakeStatuses) Status(
	id extension.ID,
) (
	ext.Status,
	error,
) {
	f.id = id
	return f.status, f.err
}

type harness struct {
	files    *fakeFiles
	actions  *fakeActions
	statuses *fakeStatuses
	engine   *gin.Engine
}

func newHarness(
	t *testing.T,
) (
	h harness,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h = harness{files: &fakeFiles{}, actions: &fakeActions{}, statuses: &fakeStatuses{}, engine: gin.New()}
	ext.Register(h.engine.Group("/v1"), h.files, h.actions, h.statuses)
	return h
}

func (h harness) send(
	t *testing.T,
	method string,
	target string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.engine.ServeHTTP(rec, req)
	return rec
}

func fileOf(
	body string,
	digest string,
) extuiview.File {
	return extuiview.File{Digest: digest, Size: int64(len(body)), Body: io.NopCloser(strings.NewReader(body))}
}

func TestRegisterMountsThreeRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
	}{
		{name: "action", method: http.MethodPost, target: "/ext/git/action", body: `{"id":"git.status","origin":"user"}`, wantStatus: http.StatusOK},
		{name: "ui", method: http.MethodGet, target: "/ext/git/ui/index.html", wantStatus: http.StatusOK},
		{name: "status", method: http.MethodGet, target: "/ext/git/status", wantStatus: http.StatusOK},
		{name: "action rejects GET", method: http.MethodGet, target: "/ext/git/action", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.files.file = fileOf("x", "d")
			rec := h.send(t, tt.method, tt.target, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
