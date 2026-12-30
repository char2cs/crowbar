package pair

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScreenOfWhatIsNoTerminalHasNoSize(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "out")
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })

	assert.Equal(t, screen{}, screenOf(file))
}

func TestScreenCountsTheLinesATextTakes(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{name: "one line", text: "abc\n", want: 1},
		{name: "empty lines count", text: "\nabc\n\n", want: 3},
		{name: "a full line does not wrap", text: "0123456789\n", want: 1},
		{name: "a longer one does", text: "012345678901234567890\n", want: 3},
		{name: "characters count, not bytes", text: "ééééééé\n", want: 1},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, screen{columns: 10, rows: 10}.linesOf(tt.text))
		})
	}
}
