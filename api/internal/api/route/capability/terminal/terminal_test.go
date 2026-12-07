package terminal_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	terminalroute "github.com/char2cs/crowbar/api/internal/api/route/capability/terminal"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errBoom = errors.New("boom")

type fakeAccess struct {
	roster    []terminalaccess.Session
	created   string
	createErr error
	killErr   error
	exists    bool
	attachErr error
	attached  chan string
	owner     string
	profileID string
	killedID  string
}

func (f *fakeAccess) CreateForThread(
	_ context.Context,
	threadID string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	f.owner, f.profileID = threadID, profileID
	return f.created, f.createErr
}

func (f *fakeAccess) CreateForSpace(
	_ context.Context,
	spaceID string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	f.owner, f.profileID = spaceID, profileID
	return f.created, f.createErr
}

func (f *fakeAccess) ForThread(string) []terminalaccess.Session {
	return f.roster
}

func (f *fakeAccess) ForSpace(string) []terminalaccess.Session {
	return f.roster
}

func (f *fakeAccess) Kill(
	_ context.Context,
	sessionID string,
) error {
	f.killedID = sessionID
	return f.killErr
}

func (f *fakeAccess) Exists(
	_ context.Context,
	_ string,
) bool {
	return f.exists
}

func (f *fakeAccess) Attach(
	_ context.Context,
	sessionID string,
	_ workbench.InputReader,
	_ workbench.OutputWriter,
) error {
	if f.attached != nil {
		f.attached <- sessionID
	}
	return f.attachErr
}

func newRouter(f *fakeAccess) *gin.Engine {
	engine := gin.New()
	v1 := engine.Group("/v1")
	terminalroute.Register(
		v1.Group("/threads/:id"),
		v1.Group("/spaces/:id"),
		f, f, f, f,
	)
	return engine
}

func do(
	router http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

type sessionView struct {
	ID     string `json:"id"`
	ChatID string `json:"chatId"`
	Status string `json:"status"`
}

type sessionsEnvelope struct {
	Data []sessionView `json:"data"`
}

func decodeSessions(
	t *testing.T,
	body string,
) []sessionView {
	t.Helper()
	var env sessionsEnvelope
	require.NoError(t, json.Unmarshal([]byte(body), &env))
	return env.Data
}

func TestRegisterMountsSocketsUnderBothScopes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		path string
	}{
		{name: "thread", path: "/v1/threads/t1/terminals/s1/ws"},
		{name: "space", path: "/v1/spaces/sp1/terminals/s1/ws"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := do(newRouter(&fakeAccess{}), http.MethodGet, tc.path, "")
			require.Equal(t, http.StatusNotFound, rec.Code)
		})
	}
}
