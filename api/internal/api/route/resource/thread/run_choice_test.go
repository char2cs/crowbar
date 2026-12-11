package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestAnswerChoice(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   usecase.AnswerRequest
		wantBody   string
	}{
		{"answers with the options", `{"optionIds":["a"],"reason":"ok","content":{"k":1}}`, nil, http.StatusOK, usecase.AnswerRequest{Thread: threadID, Choice: "c-1", Options: []string{"a"}, Reason: "ok", Content: []byte(`{"k":1}`)}, `"id":"c-1"`},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, usecase.AnswerRequest{}, ""},
		{"usecase refusal keeps its code", `{"optionIds":[]}`, usecase.ErrOptionsRequired, http.StatusBadRequest, usecase.AnswerRequest{Thread: threadID, Choice: "c-1", Options: []string{}}, "at least one option"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/choices/c-1/answer", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantCall, runs.answered)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
