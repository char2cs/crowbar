package daemon_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
)

func TestInstallReadsThePackage(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "a package", path: fake.SamplePackage(t, "1.2.0"), wantStatus: http.StatusOK, wantBody: `"version":"1.2.0"`},
		{name: "no such file", path: filepath.Join(t.TempDir(), "gone"), wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := serve(t)(http.MethodPost, "/v1/extensions", map[string]string{"path": tt.path})
			require.Equal(t, tt.wantStatus, status)
			require.Contains(t, body, tt.wantBody)
		})
	}
}
