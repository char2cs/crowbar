package decoration_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	decorationroute "github.com/char2cs/crowbar/api/internal/api/route/capability/decoration"
	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeAccess struct {
	spaceID string
	view    decorationview.SnapshotView
	err     error
}

func (f *fakeAccess) Snapshot(
	_ context.Context,
	spaceID string,
) (
	decorationview.SnapshotView,
	error,
) {
	f.spaceID = spaceID
	return f.view, f.err
}

func newRouter(access *fakeAccess) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	decorationroute.Register(engine.Group("/v1/spaces/:id"), access)
	return engine
}

func get(
	engine *gin.Engine,
	target string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestSnapshotRoute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		access fakeAccess
		status int
		want   string
	}{
		{
			name: "revision and entries",
			access: fakeAccess{view: decorationview.SnapshotView{
				Revision: 7,
				Entries: []decorationview.EntryView{{
					Owner:      "git",
					Space:      "s1",
					TargetKind: "thread",
					TargetID:   "t1",
					Surface:    "row.badges",
					Items:      []byte(`[{"text":"M"}]`),
				}},
			}},
			status: http.StatusOK,
			want: `{"success":true,"data":{"revision":7,"entries":[{"owner":"git","space":"s1",` +
				`"targetKind":"thread","targetId":"t1","surface":"row.badges","items":[{"text":"M"}]}]}}`,
		},
		{
			name:   "empty snapshot",
			access: fakeAccess{view: decorationview.SnapshotView{Entries: []decorationview.EntryView{}}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"revision":0,"entries":[]}}`,
		},
		{
			name:   "problem keeps its status",
			access: fakeAccess{err: problem.New(problem.NotFound, "space not found")},
			status: http.StatusNotFound,
		},
		{
			name:   "internal error is 500",
			access: fakeAccess{err: errors.New("sqlite: disk I/O error")},
			status: http.StatusInternalServerError,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			access := tc.access
			rec := get(newRouter(&access), "/v1/spaces/s1/decorations")
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			require.Equal(t, "s1", access.spaceID)
			requireBody(t, tc.want, rec)
		})
	}
}

func requireBody(
	t *testing.T,
	want string,
	rec *httptest.ResponseRecorder,
) {
	t.Helper()
	if want == "" {
		return
	}
	require.JSONEq(t, want, rec.Body.String())
}
