package slot_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	slotroute "github.com/char2cs/crowbar/api/internal/api/route/capability/slot"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakePuller struct {
	got   slot.Query
	calls int
	out   []slot.Contribution
	err   error
}

func (f *fakePuller) Pull(
	_ context.Context,
	query slot.Query,
) (
	[]slot.Contribution,
	error,
) {
	f.got = query
	f.calls++
	return f.out, f.err
}

func serve(
	puller *fakePuller,
	target string,
) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	slotroute.Register(engine.Group("/v1"), puller)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
	return rec
}

func TestAnswers(t *testing.T) {
	cases := []struct {
		name      string
		target    string
		out       []slot.Contribution
		err       error
		wantCode  int
		wantBody  string
		wantCalls int
		wantQuery slot.Query
	}{
		{
			name:      "merged chips are returned",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new",
			out:       []slot.Contribution{{Extension: "git", Status: slot.StatusReady}},
			wantCode:  http.StatusOK,
			wantBody:  `"Extension":"git"`,
			wantCalls: 1,
			wantQuery: slot.Query{Space: "s1", Folder: "f1", Mode: "new"},
		},
		{
			name:      "no contributor gives an empty list",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=import",
			wantCode:  http.StatusOK,
			wantBody:  `"data":[]`,
			wantCalls: 1,
			wantQuery: slot.Query{Space: "s1", Folder: "f1", Mode: "import"},
		},
		{
			name:     "unknown slot is not found",
			target:   "/v1/slots/other?space=s1&folder=f1&mode=new",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "missing folder is invalid",
			target:   "/v1/slots/new-thread.footer?space=s1&mode=new",
			wantCode: http.StatusBadRequest,
			wantBody: "folder is required",
		},
		{
			name:     "missing space is invalid",
			target:   "/v1/slots/new-thread.footer?folder=f1&mode=new",
			wantCode: http.StatusBadRequest,
			wantBody: "space is required",
		},
		{
			name:      "flow problem maps to its status",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=bad",
			err:       problem.New(problem.InvalidArgument, "slot: mode must be new or import"),
			wantCode:  http.StatusBadRequest,
			wantBody:  "mode must be new or import",
			wantCalls: 1,
			wantQuery: slot.Query{Space: "s1", Folder: "f1", Mode: "bad"},
		},
		{
			name:      "unexpected failure is internal",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new",
			err:       errors.New("boom"),
			wantCode:  http.StatusInternalServerError,
			wantCalls: 1,
			wantQuery: slot.Query{Space: "s1", Folder: "f1", Mode: "new"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			puller := &fakePuller{out: tc.out, err: tc.err}
			rec := serve(puller, tc.target)
			require.Equal(t, tc.wantCode, rec.Code)
			require.Contains(t, rec.Body.String(), tc.wantBody)
			require.Equal(t, tc.wantCalls, puller.calls)
			require.Equal(t, tc.wantQuery, puller.got)
		})
	}
}
