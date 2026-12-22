package ext_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestUIServesTheBundleReadOnly(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantRel  string
		wantType string
	}{
		{name: "script", target: "/ext/git/ui/assets/app.js", wantRel: "assets/app.js", wantType: "text/javascript"},
		{name: "page", target: "/ext/git/ui/index.html", wantRel: "index.html", wantType: "text/html"},
		{name: "unknown extension falls back to bytes", target: "/ext/git/ui/blob.zzzz", wantRel: "blob.zzzz", wantType: "application/octet-stream"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.files.file = fileOf("bundle", "sha256:abc")
			rec := h.send(t, http.MethodGet, tt.target, "")
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, "bundle", rec.Body.String())
			require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			require.Equal(t, `"sha256:abc"`, rec.Header().Get("ETag"))
			require.Contains(t, rec.Header().Get("Content-Type"), tt.wantType)
			require.Equal(t, tt.wantRel, h.files.rel)
			require.Equal(t, "git", h.files.id.String())
		})
	}
}

func TestUIFailuresMapToProblems(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "undeclared path", target: "/ext/git/ui/x.js", err: problem.New(problem.NotFound, "ui file x.js is not in the manifest"), wantStatus: http.StatusNotFound, wantBody: "not in the manifest"},
		{name: "extension off is not found with its reason", target: "/ext/git/ui/x.js", err: problem.New(problem.Conflict, "Git is off"), wantStatus: http.StatusNotFound, wantBody: "Git is off"},
		{name: "bad extension id", target: "/ext/Bad_Id/ui/x.js", wantStatus: http.StatusBadRequest, wantBody: "extension id"},
		{name: "unexpected failure", target: "/ext/git/ui/x.js", err: errors.New("disk"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.files.err = tt.err
			h.files.file = extuiview.File{}
			rec := h.send(t, http.MethodGet, tt.target, "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
