package editing_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPatchAnswers(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
		wantName   string
		wantOrder  int
		wantTheme  string
		wantBody   string
	}{
		{name: "rename", path: "/spaces/s1", body: `{"name":" New "}`, wantStatus: http.StatusNoContent, wantName: "New"},
		{name: "reorder", path: "/spaces/s1", body: `{"order":7}`, wantStatus: http.StatusNoContent, wantName: "s1", wantOrder: 7},
		{name: "both", path: "/spaces/s1", body: `{"name":"New","order":2}`, wantStatus: http.StatusNoContent, wantName: "New", wantOrder: 2},
		{name: "neither is invalid", path: "/spaces/s1", body: `{}`, wantStatus: http.StatusBadRequest, wantName: "s1"},
		{name: "theme", path: "/spaces/s1", body: `{"theme":"{\"opacity\":1}"}`, wantStatus: http.StatusNoContent, wantName: "s1", wantTheme: `{"opacity":1}`},
		{name: "a plain theme is a theme", path: "/spaces/s1", body: `{"theme":"{}","offeredTheme":"{\"opacity\":1}"}`, wantStatus: http.StatusNoContent, wantName: "s1", wantTheme: `{}`},
		{name: "a theme offered where there is none", path: "/spaces/s1", body: `{"offeredTheme":"{}"}`, wantStatus: http.StatusNoContent, wantName: "s1", wantTheme: `{}`},
		{name: "a damaged theme", path: "/spaces/s1", body: `{"theme":"{"}`, wantStatus: http.StatusBadRequest, wantName: "s1", wantBody: "this theme is damaged and cannot be read"},
		{name: "a theme that is no object", path: "/spaces/s1", body: `{"theme":"null"}`, wantStatus: http.StatusBadRequest, wantName: "s1", wantBody: "damaged"},
		{name: "an empty theme", path: "/spaces/s1", body: `{"theme":""}`, wantStatus: http.StatusBadRequest, wantName: "s1", wantBody: "damaged"},
		{name: "a damaged offer", path: "/spaces/s1", body: `{"offeredTheme":"[]"}`, wantStatus: http.StatusBadRequest, wantName: "s1", wantBody: "damaged"},
		{name: "a theme that is too large", path: "/spaces/s1", body: `{"theme":"{\"a\":\"` + strings.Repeat("x", 4096) + `\"}"}`, wantStatus: http.StatusBadRequest, wantName: "s1", wantBody: "this theme is too large to keep"},
		{name: "blank name is invalid", path: "/spaces/s1", body: `{"name":" "}`, wantStatus: http.StatusBadRequest, wantName: "s1"},
		{name: "malformed body is invalid", path: "/spaces/s1", body: `{`, wantStatus: http.StatusBadRequest, wantName: "s1"},
		{name: "unknown space", path: "/spaces/nope", body: `{"name":"x"}`, wantStatus: http.StatusNotFound, wantName: "s1"},
		{name: "unknown space for order", path: "/spaces/nope", body: `{"order":1}`, wantStatus: http.StatusNotFound, wantName: "s1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, seeded("s1")...)

			rec := f.serve(t, http.MethodPatch, tt.path, tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantName, f.world.spaces[0].Name)
			require.Equal(t, tt.wantOrder, f.world.spaces[0].Order)
			require.Equal(t, tt.wantTheme, f.world.spaces[0].Theme)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
