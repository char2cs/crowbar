package picture_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/picture"
)

const crowbarHome = "/home/test/.crowbar"

func TestPicturesKeepEachSpaceImageUnderItsOwnDirectory(t *testing.T) {
	tests := []struct {
		name  string
		space string
		want  string
	}{
		{"first space", "a", crowbarHome + "/projects/a/icon"},
		{"second space", "b", crowbarHome + "/projects/b/icon"},
	}
	pictures := picture.Pictures{Home: crowbarHome}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, pictures.PathOf(tt.space))
		})
	}
}
