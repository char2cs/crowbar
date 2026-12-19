package extension_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	extensioninstall "github.com/char2cs/crowbar/api/internal/app/usecase/extension/install"
)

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
			r.installs.installed = model.ExtensionView{ID: "quiver", Desired: "off", State: "off"}
			r.installs.err = tt.err

			rec := r.serve(t, http.MethodPost, "/extensions", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantPaths, r.installs.installPaths)
			require.Empty(t, r.power.enabled)
		})
	}
}
