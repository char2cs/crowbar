package operation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type fake struct {
	ops       []domainoperation.Operation
	err       error
	retryErr  error
	retried   [][2]string
	cancelled []string
	dismissed []string
}

func (f *fake) List(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.ops, f.err
}

func (f *fake) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.cancelled = append(f.cancelled, id)
	return domainoperation.Operation{ID: id, State: domainoperation.Cancelled, Origin: origin.UserOrigin()}, f.err
}

func (f *fake) Retry(
	_ context.Context,
	space string,
	folder string,
) error {
	f.retried = append(f.retried, [2]string{space, folder})
	return f.retryErr
}

func (f *fake) Dismiss(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.dismissed = append(f.dismissed, id)
	return domainoperation.Operation{ID: id, Dismissed: true, Origin: origin.UserOrigin()}, f.err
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
	operation.Register(engine.Group("/v1"), f, f, f)
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterMountsOperationRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "list is served", method: http.MethodGet, path: "/operations", wantStatus: http.StatusOK},
		{name: "cancel is served", method: http.MethodPost, path: "/operations/o1/cancel", wantStatus: http.StatusOK},
		{name: "retry is served", method: http.MethodPost, path: "/operations/o1/retry", wantStatus: http.StatusNoContent},
		{name: "dismiss is served", method: http.MethodDelete, path: "/operations/o1", wantStatus: http.StatusOK},
		{name: "get is not served", method: http.MethodGet, path: "/operations/o1", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fake{ops: []domainoperation.Operation{{ID: "o1", Space: "s1", Folder: "f1", Origin: origin.UserOrigin()}}}
			rec := serve(t, f, tt.method, tt.path)
			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
