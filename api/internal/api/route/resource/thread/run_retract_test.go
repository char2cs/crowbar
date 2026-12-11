package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRetract(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   [2]string
		wantBody   string
	}{
		{"retracts the request", "", nil, http.StatusOK, [2]string{threadID, "r-1"}, `"state":"retracted","text":"draft"`},
		{"busy keeps its code", "", errBusy, http.StatusConflict, [2]string{threadID, "r-1"}, `"code":"chat_busy"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/prompts/r-1/retract", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantCall, runs.retracted)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
