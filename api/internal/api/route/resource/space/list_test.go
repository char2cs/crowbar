package space_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestListAnswersSpacesByOrder(t *testing.T) {
	spaces := []domainspace.Space{
		{ID: "b", Name: "Beta", Root: "/b", Order: 1},
		{ID: "a", Name: "Alpha", Root: "/a", Order: 0, Icon: domainspace.Icon{HasImage: true, ImageVersion: 3}},
	}
	tests := []struct {
		name     string
		spaces   []domainspace.Space
		wantBody string
	}{
		{name: "ordered with avatar url", spaces: spaces, wantBody: `"data":[{"id":"a","name":"Alpha","root":"/a","order":0,"avatarUrl":"/v1/spaces/a/icon?v=3"},{"id":"b","name":"Beta","root":"/b","order":1}]`},
		{name: "empty is an empty array", spaces: nil, wantBody: `"data":[]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newFixture(t, tt.spaces...).serve(t, http.MethodGet, "/spaces", "")

			require.Equal(t, http.StatusOK, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
