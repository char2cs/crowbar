package terminal_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model"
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
			fake:     fakeAccess{theme: model.TerminalThemeView{Background: "#000", Foreground: "#fff"}},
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
