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
	"github.com/char2cs/crowbar/api/internal/app/model/slotview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type call struct {
	space  string
	folder string
	slot   string
	mode   string
}

type fakeSlots struct {
	got   call
	calls int
	out   []slotview.View
	err   error
}

func (f *fakeSlots) Slots(
	_ context.Context,
	space string,
	folder string,
	slot string,
	mode string,
) (
	[]slotview.View,
	error,
) {
	f.got = call{space: space, folder: folder, slot: slot, mode: mode}
	f.calls++
	return f.out, f.err
}

func serve(
	slots *fakeSlots,
	target string,
) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	slotroute.Register(engine.Group("/v1"), slots)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
	return rec
}

func TestAnswers(t *testing.T) {
	cases := []struct {
		name      string
		target    string
		out       []slotview.View
		err       error
		wantCode  int
		wantBody  string
		wantCalls int
		wantCall  call
	}{
		{
			name:      "merged chips are returned",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new",
			out:       []slotview.View{{Extension: "git", Status: "ready"}},
			wantCode:  http.StatusOK,
			wantBody:  `"extension":"git"`,
			wantCalls: 1,
			wantCall:  call{space: "s1", folder: "f1", slot: "new-thread.footer", mode: "new"},
		},
		{
			name:      "no contributor gives an empty list",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=import",
			wantCode:  http.StatusOK,
			wantBody:  `"data":[]`,
			wantCalls: 1,
			wantCall:  call{space: "s1", folder: "f1", slot: "new-thread.footer", mode: "import"},
		},
		{
			name:      "unknown slot is not found",
			target:    "/v1/slots/other?space=s1&folder=f1&mode=new",
			err:       problem.New(problem.NotFound, "slot not found"),
			wantCode:  http.StatusNotFound,
			wantCalls: 1,
			wantCall:  call{space: "s1", folder: "f1", slot: "other", mode: "new"},
		},
		{
			name:      "Space level: empty folder -> 200 with the views",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=&mode=new",
			out:       []slotview.View{{Extension: "git", Status: "ready"}},
			wantCode:  http.StatusOK,
			wantBody:  `"extension":"git"`,
			wantCalls: 1,
			wantCall:  call{space: "s1", slot: "new-thread.footer", mode: "new"},
		},
		{
			name:      "missing space is invalid",
			target:    "/v1/slots/new-thread.footer?folder=f1&mode=new",
			err:       problem.New(problem.InvalidArgument, "slot space is required"),
			wantCode:  http.StatusBadRequest,
			wantBody:  "space is required",
			wantCalls: 1,
			wantCall:  call{folder: "f1", slot: "new-thread.footer", mode: "new"},
		},
		{
			name:      "unexpected failure is internal",
			target:    "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new",
			err:       errors.New("boom"),
			wantCode:  http.StatusInternalServerError,
			wantCalls: 1,
			wantCall:  call{space: "s1", folder: "f1", slot: "new-thread.footer", mode: "new"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			slots := &fakeSlots{out: tc.out, err: tc.err}
			rec := serve(slots, tc.target)
			require.Equal(t, tc.wantCode, rec.Code)
			require.Contains(t, rec.Body.String(), tc.wantBody)
			require.Equal(t, tc.wantCalls, slots.calls)
			require.Equal(t, tc.wantCall, slots.got)
		})
	}
}
