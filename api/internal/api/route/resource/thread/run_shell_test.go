package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStopShell(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   [2]string
		wantBody   string
	}{
		{"stops the shell", "", nil, http.StatusAccepted, [2]string{threadID, "s-1"}, `"id":"s-1"`},
		{"failure keeps its code", "", errBusy, http.StatusConflict, [2]string{threadID, "s-1"}, `"code":"chat_busy"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/shells/s-1/stop", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantCall, runs.shell)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
