package hometree

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnsupported_NamesTheKind(t *testing.T) {
	for kind, mode := range map[string]fs.FileMode{
		"symlink":        fs.ModeSymlink,
		"socket":         fs.ModeSocket,
		"device":         fs.ModeDevice | fs.ModeCharDevice,
		"named pipe":     fs.ModeNamedPipe,
		"irregular file": fs.ModeIrregular,
	} {
		err := Unsupported("/state/odd", mode)

		require.ErrorContains(t, err, "/state/odd")
		require.ErrorContains(t, err, "unsupported "+kind)
	}
}
