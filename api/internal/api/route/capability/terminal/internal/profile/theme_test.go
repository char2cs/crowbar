package profile_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

func TestGetTheme(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		fake     fakeAccess
		status   int
		wantBody string
	}{
		{
			name:     "returns the host theme",
			fake:     fakeAccess{theme: terminalview.ThemeView{Background: "#000", Foreground: "#fff"}},
			status:   http.StatusOK,
			wantBody: `{"success":true,"data":{"bg":"#000","fg":"#fff"}}`,
		},
		{
			name:   "read failure is reported",
			fake:   fakeAccess{readErr: errBoom},
			status: http.StatusInternalServerError,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := tc.fake
			rec := do(newRouter(&fake), http.MethodGet, "/v1/terminal/theme", "")
			requireResponse(t, rec, tc.status, tc.wantBody)
		})
	}
}

func TestSetTheme(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		fake      fakeAccess
		body      string
		status    int
		wantTheme terminalview.ThemeView
	}{
		{
			name:      "saves the theme",
			body:      `{"bg":"#000","fg":"#fff"}`,
			status:    http.StatusNoContent,
			wantTheme: terminalview.ThemeView{Background: "#000", Foreground: "#fff"},
		},
		{
			name:   "malformed body is rejected",
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:      "save failure is reported",
			fake:      fakeAccess{writeErr: errors.New("boom")},
			body:      `{"bg":"#000"}`,
			status:    http.StatusInternalServerError,
			wantTheme: terminalview.ThemeView{Background: "#000"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := tc.fake
			rec := do(newRouter(&fake), http.MethodPut, "/v1/terminal/theme", tc.body)
			requireResponse(t, rec, tc.status, "")
			require.Equal(t, tc.wantTheme, fake.savedTheme)
		})
	}
}
