package installation_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestUninstallAnswers(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		notice     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "off extension is removed",
			wantStatus: http.StatusOK,
			wantBody:   `"id":"quiver"`,
		},
		{
			name:       "removal with something to say carries it",
			notice:     "quiver was removed",
			wantStatus: http.StatusOK,
			wantBody:   `"notice":"quiver was removed"`,
		},
		{
			name:       "extension that is on is refused as conflict",
			err:        registry.ErrStillOn,
			wantStatus: http.StatusConflict,
			wantBody:   "Turn it off in Crowbar first",
		},
		{
			name:       "bundled extension is refused as forbidden",
			err:        problem.New(problem.Forbidden, "bundled extensions can be turned off, not uninstalled"),
			wantStatus: http.StatusForbidden,
			wantBody:   "turned off, not uninstalled",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.installs.err, r.installs.notice = tt.err, tt.notice

			rec := r.serve(t, http.MethodDelete, "/extensions/quiver", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []string{"quiver"}, r.installs.uninstalled)
		})
	}
}
