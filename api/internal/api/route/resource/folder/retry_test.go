package folder_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRetryAnswers(t *testing.T) {
	tests := []struct {
		name       string
		fake       *fakeEngine
		wantStatus int
		wantBody   string
	}{
		{name: "failed folder is retried", fake: &fakeEngine{}, wantStatus: http.StatusOK, wantBody: `"id":"f1"`},
		{name: "folder that is not failed is refused", fake: &fakeEngine{retryErr: problem.New(problem.Conflict, "folder is not failed")}, wantStatus: http.StatusConflict, wantBody: "folder is not failed"},
		{name: "unknown folder is not found", fake: &fakeEngine{retryErr: problem.ErrNotFound}, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodPost, "/spaces/s1/folders/f1/retry", "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []string{"s1/f1"}, tt.fake.retried)
		})
	}
}
