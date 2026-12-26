package scope_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/scope"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
)

const (
	spaceID  = "space-1"
	threadID = "4f1c2c0e-6b1f-4a8e-9d5f-0c1f7a1b2c3d"
)

var errBoom = errors.New("boom")

type fakeReads struct {
	record threadview.View
	err    error
}

func (f fakeReads) Get(
	_ context.Context,
	_ string,
) (
	threadview.View,
	error,
) {
	return f.record, f.err
}

func (f fakeReads) List(
	_ context.Context,
	_ string,
) (
	[]threadview.View,
	error,
) {
	return nil, f.err
}

func (f fakeReads) Snapshot(
	_ context.Context,
	_ string,
) (
	threadview.View,
	error,
) {
	return f.record, f.err
}

func TestInSpaceGuardsEveryThreadRoute(t *testing.T) {
	tests := []struct {
		name       string
		reads      fakeReads
		wantStatus int
		wantPassed bool
	}{
		{"thread of the space passes", fakeReads{record: threadview.View{ID: threadID, Space: spaceID}}, http.StatusOK, true},
		{"thread of another space is not found", fakeReads{record: threadview.View{ID: threadID, Space: "other"}}, http.StatusNotFound, false},
		{"lookup failure is reported", fakeReads{err: errBoom}, http.StatusInternalServerError, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, passed := serveInSpace(t, tt.reads)

			require.Equal(t, tt.wantStatus, status)
			require.Equal(t, tt.wantPassed, passed)
		})
	}
}

func serveInSpace(
	t *testing.T,
	reads fakeReads,
) (
	status int,
	passed bool,
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET(scope.Thread, func(c *gin.Context) {
		passed = scope.InSpace(c, reads)
		if passed {
			c.Status(http.StatusOK)
		}
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/spaces/"+spaceID+"/threads/"+threadID, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec.Code, passed
}
