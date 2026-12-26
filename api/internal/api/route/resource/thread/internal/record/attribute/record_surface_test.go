package attribute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSwitchSurface(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		err         error
		wantStatus  int
		wantSurface string
	}{
		{"switches to the terminal", "/switch-to-terminal", nil, http.StatusOK, surfaceTerminal},
		{"switches to the native chat", "/switch-to-native", nil, http.StatusNoContent, surfaceChat},
		{"terminal failure is reported", "/switch-to-terminal", errEngine, http.StatusInternalServerError, surfaceTerminal},
		{"native failure is reported", "/switch-to-native", errEngine, http.StatusInternalServerError, surfaceChat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPost, "/"+threadID+tt.path, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantSurface, fake.surface)
		})
	}
}
