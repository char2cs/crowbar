package operation_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRetryAnswers(t *testing.T) {
	known := []domainoperation.Operation{
		{ID: "o1", Space: "s1", Folder: "f1", Origin: origin.UserOrigin()},
		{ID: "o2", Space: "s2", Folder: "f2", Origin: origin.UserOrigin()},
	}
	tests := []struct {
		name        string
		fake        *fake
		path        string
		wantStatus  int
		wantRetried [][2]string
	}{
		{
			name:        "retries the folder of the stored operation",
			fake:        &fake{ops: known},
			path:        "/operations/o2/retry",
			wantStatus:  http.StatusNoContent,
			wantRetried: [][2]string{{"s2", "f2"}},
		},
		{
			name:       "unknown operation is not found",
			fake:       &fake{ops: known},
			path:       "/operations/nope/retry",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "listing failure is mapped",
			fake:       &fake{err: problem.New(problem.Unavailable, "down")},
			path:       "/operations/o1/retry",
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:        "retry refusal is mapped",
			fake:        &fake{ops: known, retryErr: problem.New(problem.Conflict, "not failed")},
			path:        "/operations/o1/retry",
			wantStatus:  http.StatusConflict,
			wantRetried: [][2]string{{"s1", "f1"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.fake, http.MethodPost, tt.path)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantRetried, tt.fake.retried)
		})
	}
}
