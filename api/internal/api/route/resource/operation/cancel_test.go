package operation_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCancelAnswers(t *testing.T) {
	tests := []struct {
		name       string
		fake       *fake
		wantStatus int
		wantBody   string
	}{
		{name: "cancels the operation", fake: &fake{}, wantStatus: http.StatusOK, wantBody: `"state":"cancelled"`},
		{
			name:       "unknown operation is not found",
			fake:       &fake{err: problem.New(problem.NotFound, "no such operation")},
			wantStatus: http.StatusNotFound,
			wantBody:   "no such operation",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.fake, http.MethodPost, "/operations/o1/cancel")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []string{"o1"}, tt.fake.cancelled)
		})
	}
}
