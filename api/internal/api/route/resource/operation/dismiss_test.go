package operation_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDismissAnswers(t *testing.T) {
	tests := []struct {
		name       string
		fake       *fake
		wantStatus int
		wantBody   string
	}{
		{name: "dismisses the operation", fake: &fake{}, wantStatus: http.StatusOK, wantBody: `"dismissed":true`},
		{
			name:       "running operation conflicts",
			fake:       &fake{err: problem.New(problem.Conflict, "still running")},
			wantStatus: http.StatusConflict,
			wantBody:   "still running",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.fake, http.MethodDelete, "/operations/o1")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []string{"o1"}, tt.fake.dismissed)
		})
	}
}
