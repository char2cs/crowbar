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
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errBoom = errors.New("boom")

type fakeAccess struct {
	roster     []roster.Session
	created    string
	createErr  error
	killErr    error
	exists     bool
	attachErr  error
	attached   chan string
	owner      string
	profileID  string
	killedID   string
	theme      terminalview.ThemeView
	profiles   []terminalview.ProfileView
	readErr    error
	writeErr   error
	savedTheme terminalview.ThemeView
	written    terminalview.ProfileView
	deletedID  string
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

func (f *fakeAccess) CreateForRow(
	_ context.Context,
	folderID string,
	profileID string,
) (
	string,
	error,
) {
	f.owner, f.profileID = folderID, profileID
	return f.created, f.createErr
}

func (f *fakeAccess) ForRow(string) []roster.Session {
	return nil
}

func (f *fakeAccess) ForThread(string) []roster.Session {
	return f.roster
}

func (f *fakeAccess) ForSpace(string) []roster.Session {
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
	_ attachment.Reader,
	_ attachment.Writer,
) error {
	if f.attached != nil {
		f.attached <- sessionID
	}
	return f.attachErr
}

func (f *fakeAccess) Get(
	_ context.Context,
) (
	terminalview.ThemeView,
	error,
) {
	return f.theme, f.readErr
}

func (f *fakeAccess) Set(
	_ context.Context,
	theme terminalview.ThemeView,
) error {
	f.savedTheme = theme
	return f.writeErr
}

func (f *fakeAccess) Create(
	_ context.Context,
	profile terminalview.ProfileView,
) (
	terminalview.ProfileView,
	error,
) {
	f.written = profile
	if profile.ID == "" {
		profile.ID = "generated"
	}
	return profile, f.writeErr
}

func (f *fakeAccess) Update(
	_ context.Context,
	profile terminalview.ProfileView,
) (
	terminalview.ProfileView,
	error,
) {
	f.written = profile
	return profile, f.writeErr
}

func (f *fakeAccess) Delete(
	_ context.Context,
	id string,
) error {
	f.deletedID = id
	return f.writeErr
}

func (f *fakeAccess) List(
	_ context.Context,
) (
	[]terminalview.ProfileView,
	error,
) {
	return f.profiles, f.readErr
}

func (f *fakeAccess) Profile(
	_ context.Context,
	id string,
) (
	terminalview.ProfileView,
	error,
) {
	if f.readErr != nil {
		return terminalview.ProfileView{}, f.readErr
	}
	for _, p := range f.profiles {
		if p.ID == id {
			return p, nil
		}
	}
	return terminalview.ProfileView{}, workbench.ErrProfileNotFound
}

func newRouter(f *fakeAccess) *gin.Engine {
	engine := gin.New()
	v1 := engine.Group("/v1")
	terminalroute.Register(
		v1.Group("/threads/:id"),
		v1.Group("/spaces/:id"),
		v1.Group("/rows/:id"),
		v1.Group("/terminal"),
		f, f, f, f, f, f, f,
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
