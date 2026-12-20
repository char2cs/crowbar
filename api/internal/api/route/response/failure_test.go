package response_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFail_MapsEveryCodeToItsStatus(t *testing.T) {
	tests := map[problem.Code]int{
		problem.InvalidArgument:                    http.StatusBadRequest,
		problem.Forbidden:                          http.StatusForbidden,
		problem.NotFound:                           http.StatusNotFound,
		problem.Conflict:                           http.StatusConflict,
		problem.Locked:                             http.StatusConflict,
		problem.TooLarge:                           http.StatusRequestEntityTooLarge,
		problem.Unprocessable:                      http.StatusUnprocessableEntity,
		problem.FailedDependency:                   http.StatusFailedDependency,
		problem.Internal:                           http.StatusInternalServerError,
		problem.BadGateway:                         http.StatusBadGateway,
		problem.Unavailable:                        http.StatusServiceUnavailable,
		problem.Timeout:                            http.StatusGatewayTimeout,
		problem.ChatBusy:                           http.StatusConflict,
		problem.RequestOutcomeUncertain:            http.StatusConflict,
		problem.RequestIDConflict:                  http.StatusConflict,
		problem.PromptSubmitUnsupported:            http.StatusUnprocessableEntity,
		problem.LiveTUIRequired:                    http.StatusUnprocessableEntity,
		problem.SessionLost:                        http.StatusConflict,
		problem.PromptWithProvider:                 http.StatusConflict,
		problem.CatalogUnsupported:                 http.StatusUnprocessableEntity,
		problem.CatalogTimeout:                     http.StatusGatewayTimeout,
		problem.CatalogCommandUnavailable:          http.StatusFailedDependency,
		problem.CatalogOutputLimit:                 http.StatusBadGateway,
		problem.CatalogCommandFailed:               http.StatusBadGateway,
		problem.CatalogMalformedOutput:             http.StatusBadGateway,
		problem.CatalogSuperseded:                  http.StatusConflict,
		problem.HostDocumentRequiresLocalTransport: http.StatusForbidden,
		problem.DaemonStateDocument:                http.StatusForbidden,
		problem.IDConflict:                         http.StatusConflict,
		problem.OperationIDConflict:                http.StatusConflict,
		problem.OperationRunning:                   http.StatusConflict,
		problem.TreeCycle:                          http.StatusConflict,
		problem.TreeNotAContainer:                  http.StatusConflict,
		problem.TreeCrossContext:                   http.StatusConflict,
		problem.TreeSubtreeWorking:                 http.StatusConflict,
		problem.WatchLimit:                         http.StatusInsufficientStorage,
		problem.DaemonMigrating:                    http.StatusServiceUnavailable,
		problem.DaemonHalted:                       http.StatusServiceUnavailable,
		problem.DaemonReportUnencodable:            http.StatusInternalServerError,
		problem.Interrupted:                        http.StatusInternalServerError,
		problem.Partial:                            http.StatusInternalServerError,
	}
	for code, status := range tests {
		t.Run(string(code), func(t *testing.T) {
			ctx, rec := newContext(t)

			response.Fail(ctx, problem.New(code, "message"))

			assert.Equal(t, status, rec.Code)
			assert.JSONEq(
				t,
				fmt.Sprintf(`{"success":false,"error":"message","code":%q}`, code),
				rec.Body.String(),
			)
		})
	}
}

func TestFail_UnauthorizedKeepsItsStatus(t *testing.T) {
	ctx, rec := newContext(t)

	response.Fail(ctx, problem.New(problem.Unauthorized, "message"))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"success":false,"error":"message","code":"unauthorized"}`, rec.Body.String())
}

func TestFail_WrappedSentinel(t *testing.T) {
	ctx, rec := newContext(t)

	response.Fail(ctx, fmt.Errorf("x: %w", problem.ErrNotFound))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"success":false,"error":"x: not found","code":"not_found"}`, rec.Body.String())
	assert.Empty(t, ctx.Errors)
}

func TestFail_UncodedErrorIsInternalAndNoted(t *testing.T) {
	ctx, rec := newContext(t)
	err := fmt.Errorf("repos: list: %w", errors.New("db down"))

	response.Fail(ctx, err)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"success":false,"error":"repos: list: db down","code":"internal"}`, rec.Body.String())
	require.Len(t, ctx.Errors, 1)
	assert.Equal(t, err.Error(), ctx.Errors[0].Error())
}

func TestFail_CarriesData(t *testing.T) {
	ctx, rec := newContext(t)
	refused := &problem.Error{Code: problem.Conflict, Message: "refused", Data: map[string]any{"k": "v"}}

	response.Fail(ctx, refused)

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.JSONEq(t, `{"success":false,"error":"refused","code":"conflict","data":{"k":"v"}}`, rec.Body.String())
}

func TestWriteErr(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		wantCode  problem.Code
		wantNoted int
	}{
		{name: "not found", status: http.StatusNotFound, wantCode: problem.NotFound, wantNoted: 0},
		{name: "bad gateway", status: http.StatusBadGateway, wantCode: problem.BadGateway, wantNoted: 1},
		{name: "teapot falls to internal", status: http.StatusTeapot, wantCode: problem.Internal, wantNoted: 0},
		{name: "server failure is noted", status: http.StatusInternalServerError, wantCode: problem.Internal, wantNoted: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, rec := newContext(t)

			response.WriteErr(ctx, tt.status, "boom")

			assert.Equal(t, tt.status, rec.Code)
			assert.JSONEq(
				t,
				fmt.Sprintf(`{"success":false,"error":"boom","code":%q}`, tt.wantCode),
				rec.Body.String(),
			)
			assert.Len(t, ctx.Errors, tt.wantNoted)
		})
	}
}

func TestNoteError(t *testing.T) {
	ctx, _ := newContext(t)

	response.NoteError(ctx, errors.New("first"))
	response.NoteError(ctx, errors.New("second"))

	require.Len(t, ctx.Errors, 2)
	assert.Equal(t, "second", ctx.Errors[1].Error())
}

func TestFailLive(t *testing.T) {
	tests := []struct {
		name       string
		client     func(*testing.T) context.Context
		wantStatus int
		wantBody   bool
	}{
		{"live client gets the mapped failure", liveContext, http.StatusNotFound, true},
		{"gone client gets nothing", goneContext, http.StatusOK, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, rec := newContext(t)
			ctx.Request = httptest.NewRequestWithContext(tt.client(t), http.MethodGet, "/", nil)

			response.FailLive(ctx, problem.ErrNotFound)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.Len() > 0)
		})
	}
}

func liveContext(
	t *testing.T,
) context.Context {
	t.Helper()
	live, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	return live
}

func goneContext(
	t *testing.T,
) context.Context {
	t.Helper()
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	return gone
}
