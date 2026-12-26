package cancellation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation/internal/cancellation"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fake struct {
	err       error
	cancelled []string
}

func (f *fake) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.cancelled = append(f.cancelled, id)
	return domainoperation.Operation{ID: id, State: domainoperation.Cancelled, Origin: event.UserOrigin()}, f.err
}

func serve(
	t *testing.T,
	f *fake,
	method string,
	path string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	cancellation.Register(engine.Group("/v1"), f)
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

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
