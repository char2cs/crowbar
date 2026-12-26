package editing_test

import (
	"net/http"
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
	}{
		{name: "rename", path: "/spaces/s1", body: `{"name":" New "}`, wantStatus: http.StatusNoContent, wantName: "New"},
		{name: "reorder", path: "/spaces/s1", body: `{"order":7}`, wantStatus: http.StatusNoContent, wantName: "s1", wantOrder: 7},
		{name: "both", path: "/spaces/s1", body: `{"name":"New","order":2}`, wantStatus: http.StatusNoContent, wantName: "New", wantOrder: 2},
		{name: "neither is invalid", path: "/spaces/s1", body: `{}`, wantStatus: http.StatusBadRequest, wantName: "s1"},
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
		})
	}
}
