package space_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestServeIconAnswers(t *testing.T) {
	spaces := []domainspace.Space{
		{ID: "pic", Icon: domainspace.Icon{HasImage: true, ImageVersion: 1}},
		{ID: "plain"},
	}
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantServed []string
	}{
		{name: "space with an image", path: "/spaces/pic/icon", wantStatus: http.StatusOK, wantServed: []string{crowbarHome + "/projects/pic/icon"}},
		{name: "space without an image", path: "/spaces/plain/icon", wantStatus: http.StatusNotFound},
		{name: "unknown space", path: "/spaces/nope/icon", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, spaces...)

			rec := f.serve(t, http.MethodGet, tt.path, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantServed, f.pictures.served)
		})
	}
}
