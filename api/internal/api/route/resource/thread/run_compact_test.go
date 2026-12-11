package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompact(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   string
		wantBody   string
	}{
		{"accepts the compaction", "", nil, http.StatusAccepted, threadID, `"id":"` + threadID + `"`},
		{"busy keeps its code", "", errBusy, http.StatusConflict, threadID, `"code":"chat_busy"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/compact", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantCall, runs.compacted)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
