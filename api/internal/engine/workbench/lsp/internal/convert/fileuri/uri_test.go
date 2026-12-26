package fileuri_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
)

func TestPathFromURIStripsTheFileScheme(t *testing.T) {
	cases := []struct {
		name string
		uri  string
		want string
	}{
		{name: "file scheme", uri: "file:///home/user/project/main.go", want: "/home/user/project/main.go"},
		{name: "bare path", uri: "/home/user/project/main.go", want: "/home/user/project/main.go"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, fileuri.PathFromURI(tc.uri))
		})
	}
}

func TestURIFromPathAddsTheFileScheme(t *testing.T) {
	assert.Equal(t, "file:///home/user/project/main.go", fileuri.URIFromPath("/home/user/project/main.go"))
}

func TestURIAndPathRoundTrip(t *testing.T) {
	const original = "/home/user/project/main.go"
	assert.Equal(t, original, fileuri.PathFromURI(fileuri.URIFromPath(original)))
}
