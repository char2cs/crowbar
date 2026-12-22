package dismissal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation/internal/dismissal"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fake struct {
	err       error
	dismissed []string
}

func (f *fake) Dismiss(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.dismissed = append(f.dismissed, id)
	return domainoperation.Operation{ID: id, Dismissed: true, Origin: event.UserOrigin()}, f.err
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
	dismissal.Register(engine.Group("/v1"), f)
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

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
