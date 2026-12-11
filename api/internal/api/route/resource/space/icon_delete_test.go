package space_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestDeleteIconAnswers(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantRemoved []string
		wantImage   bool
	}{
		{name: "removes the file and clears the icon", path: "/spaces/s1/icon", wantStatus: http.StatusNoContent, wantRemoved: []string{crowbarHome + "/projects/s1/icon"}},
		{name: "unknown space", path: "/spaces/nope/icon", wantStatus: http.StatusNotFound, wantImage: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, domainspace.Space{ID: "s1", Icon: domainspace.Icon{HasImage: true, Emoji: "x"}})

			rec := f.serve(t, http.MethodDelete, tt.path, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantRemoved, f.pictures.removed)
			require.Equal(t, tt.wantImage, f.world.spaces[0].Icon.HasImage)
		})
	}
}
