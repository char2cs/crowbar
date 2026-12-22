package profile_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/terminal/internal/profile"
	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errBoom = errors.New("boom")

type fakeAccess struct {
	theme      model.TerminalThemeView
	profiles   []model.TerminalProfileView
	readErr    error
	writeErr   error
	savedTheme model.TerminalThemeView
	written    model.TerminalProfileView
	deletedID  string
}

func (f *fakeAccess) Get(
	_ context.Context,
) (
	model.TerminalThemeView,
	error,
) {
	return f.theme, f.readErr
}

func (f *fakeAccess) Set(
	_ context.Context,
	theme model.TerminalThemeView,
) error {
	f.savedTheme = theme
	return f.writeErr
}

func (f *fakeAccess) Create(
	_ context.Context,
	terminalProfile model.TerminalProfileView,
) (
	model.TerminalProfileView,
	error,
) {
	f.written = terminalProfile
	if terminalProfile.ID == "" {
		terminalProfile.ID = "generated"
	}
	return terminalProfile, f.writeErr
}

func (f *fakeAccess) Update(
	_ context.Context,
	terminalProfile model.TerminalProfileView,
) (
	model.TerminalProfileView,
	error,
) {
	f.written = terminalProfile
	return terminalProfile, f.writeErr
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
	[]model.TerminalProfileView,
	error,
) {
	return f.profiles, f.readErr
}

func (f *fakeAccess) Profile(
	_ context.Context,
	id string,
) (
	model.TerminalProfileView,
	error,
) {
	if f.readErr != nil {
		return model.TerminalProfileView{}, f.readErr
	}
	for _, p := range f.profiles {
		if p.ID == id {
			return p, nil
		}
	}
	return model.TerminalProfileView{}, workbench.ErrProfileNotFound
}

func newRouter(f *fakeAccess) *gin.Engine {
	engine := gin.New()
	profile.Register(engine.Group("/v1").Group("/terminal"), f, f, f)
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

func requireResponse(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	status int,
	wantBody string,
) {
	t.Helper()
	require.Equal(t, status, rec.Code, rec.Body.String())
	if wantBody != "" {
		require.JSONEq(t, wantBody, rec.Body.String())
	}
}
