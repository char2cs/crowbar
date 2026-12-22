package operation_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestListAnswers(t *testing.T) {
	tests := []struct {
		name       string
		fake       *fake
		wantStatus int
		wantBody   string
	}{
		{
			name: "lists operations as views",
			fake: &fake{ops: []domainoperation.Operation{
				{ID: "o1", Kind: domainoperation.ThreadCreate, Space: "s1", Origin: origin.UserOrigin()},
			}},
			wantStatus: http.StatusOK,
			wantBody:   `"id":"o1"`,
		},
		{name: "none is an empty list", fake: &fake{}, wantStatus: http.StatusOK, wantBody: `"data":[]`},
		{
			name:       "failure is mapped",
			fake:       &fake{err: problem.New(problem.Unavailable, "store down")},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   "store down",
		},
		{name: "unclassified failure is internal", fake: &fake{err: errors.New("boom")}, wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.fake, http.MethodGet, "/operations")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
