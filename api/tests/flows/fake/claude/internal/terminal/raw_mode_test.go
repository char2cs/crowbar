package terminal

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnterRawMode(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "stdin")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, file.Close()) })
	tests := []struct {
		name   string
		source io.Reader
	}{
		{name: "a reader that is no file", source: strings.NewReader("")},
		{name: "a file that is no terminal", source: file},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, EnterRawMode(tc.source))
		})
	}
}
