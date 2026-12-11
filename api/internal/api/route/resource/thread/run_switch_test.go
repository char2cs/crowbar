package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestSwitchProvider(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   usecase.SwitchRequest
		wantBody   string
	}{
		{"switches provider and surface", `{"provider":"codex","surface":"terminal"}`, nil, http.StatusOK, usecase.SwitchRequest{Thread: threadID, Provider: "codex", Surface: "terminal"}, `"id":"runner-3"`},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, usecase.SwitchRequest{}, ""},
		{"usecase refusal keeps its code", `{"surface":"x"}`, errBusy, http.StatusConflict, usecase.SwitchRequest{Thread: threadID, Surface: "x"}, `"code":"chat_busy"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/switch", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantCall, runs.switched)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
