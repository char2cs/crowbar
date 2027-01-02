package tty

import (
	"bufio"
	"io"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDimension(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want uint16
	}{
		{name: "zero clamps up", in: 0, want: 1},
		{name: "negative clamps up", in: -5, want: 1},
		{name: "in range", in: 80, want: 80},
		{name: "overflow clamps down", in: math.MaxUint16 + 10, want: math.MaxUint16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Dimension(tt.in)) })
	}
}

func TestCommand(t *testing.T) {
	t.Run("an unknown binary reports the lookup error", func(t *testing.T) {
		_, err := Command("crowbar-no-such-binary", nil, "", nil)
		require.Error(t, err)
	})
	t.Run("a known binary resolves its path", func(t *testing.T) {
		cmd, err := Command("sh", []string{"-c", "true"}, "/tmp", []string{"A=1"})
		require.NoError(t, err)
		assert.Equal(t, []string{"sh", "-c", "true"}, cmd.Args)
		assert.Equal(t, "/tmp", cmd.Dir)
		assert.Equal(t, []string{"A=1"}, cmd.Env)
	})
}

func TestStart(t *testing.T) {
	cmd, err := Command("/bin/sh", []string{"-c", "exit 3"}, t.TempDir(), nil)
	require.NoError(t, err)
	ptmx, err := Start(cmd, 80, 24)
	require.NoError(t, err)
	t.Cleanup(func() { Close(ptmx) })
	assert.Equal(t, 3, Reap(cmd))
}

func TestStartErasesWholeCharacters(t *testing.T) {
	for _, letter := range []string{"a", "é", "ñ", "\u00a0", "語", "😀"} {
		t.Run(letter, func(t *testing.T) {
			cmd, err := Command("/bin/sh", []string{"-c", "stty -echo; echo ready; exec head -n 1"}, t.TempDir(), nil)
			require.NoError(t, err)
			ptmx, err := Start(cmd, 80, 24)
			require.NoError(t, err)
			t.Cleanup(func() {
				Reap(cmd)
				Close(ptmx)
			})
			written := bufio.NewScanner(ptmx)
			require.True(t, written.Scan())

			_, err = io.WriteString(ptmx, "git"+letter+"\x7f status\n")

			require.NoError(t, err)
			require.True(t, written.Scan())
			assert.Equal(t, "git status", written.Text())
		})
	}
}
