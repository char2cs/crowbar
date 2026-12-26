package space_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestGetAnswers(t *testing.T) {
	spaces := []domainspace.Space{{ID: "s1", Name: "One", Root: "/one", Icon: domainspace.Icon{Emoji: "x"}}}
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "known space", path: "/spaces/s1", wantStatus: http.StatusOK, wantBody: `"id":"s1","name":"One","root":"/one","order":0,"avatarEmoji":"x"`},
		{name: "unknown space", path: "/spaces/nope", wantStatus: http.StatusNotFound, wantBody: `"success":false`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newFixture(t, spaces...).serve(t, http.MethodGet, tt.path, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestBodiesCarryNoRepositoryVocabulary(t *testing.T) {
	f := newFixture(t, seeded("s1")...)
	bodies := []string{
		f.serve(t, http.MethodGet, "/spaces", "").Body.String(),
		f.serve(t, http.MethodGet, "/spaces/s1", "").Body.String(),
		f.serve(t, http.MethodDelete, "/spaces/s1", "").Body.String(),
	}
	for _, body := range bodies {
		for _, word := range []string{"repo", "workspace", "import", "branch", "worktree", "lastactivity", "status"} {
			require.NotContains(t, strings.ToLower(body), word)
		}
	}
}
