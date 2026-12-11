package space_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestPicturesKeepEachSpaceImageUnderItsOwnDirectory(t *testing.T) {
	spaces := []domainspace.Space{
		{ID: "a", Icon: domainspace.Icon{HasImage: true}},
		{ID: "b", Icon: domainspace.Icon{HasImage: true}},
	}
	f := newFixture(t, spaces...)

	f.serve(t, http.MethodGet, "/spaces/a/icon", "")
	f.serve(t, http.MethodGet, "/spaces/b/icon", "")

	require.Equal(
		t,
		[]string{crowbarHome + "/projects/a/icon", crowbarHome + "/projects/b/icon"},
		f.pictures.served,
	)
}
