package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnswerTerminalWait(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   [2]string
		wantBody   string
	}{
		{"answers the wait", `{"answerId":"a-1"}`, nil, http.StatusOK, [2]string{threadID, "a-1"}, `"id":"` + threadID + `"`},
		{"missing answer id is refused", `{}`, nil, http.StatusBadRequest, [2]string{}, "answerId is required"},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, [2]string{}, "answerId is required"},
		{"busy keeps its code", `{"answerId":"a-1"}`, errBusy, http.StatusConflict, [2]string{threadID, "a-1"}, `"code":"chat_busy"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/terminal-wait/answer", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantCall, runs.waited)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
