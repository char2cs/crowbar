package prompt_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSendQueued(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"lets the queue go on", nil, http.StatusNoContent, ""},
		{"a refusal keeps its code", errBusy, http.StatusConflict, `"code":"chat_busy"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), "/"+threadID+"/queue/send", "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, threadID, runs.released)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
