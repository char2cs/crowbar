package terminal

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type failingWriter struct{}

func (failingWriter) Write(
	_ []byte,
) (
	written int,
	err error,
) {
	return 0, errors.New("closed")
}

func TestScreen(t *testing.T) {
	tests := []struct {
		name string
		draw func(*Screen)
		want string
	}{
		{name: "print", draw: func(s *Screen) { s.Print("a") }, want: "a"},
		{name: "line", draw: func(s *Screen) { s.Line("a") }, want: "a\n"},
		{name: "both", draw: func(s *Screen) { s.Print("a"); s.Line("b") }, want: "ab\n"},
		{name: "muted print", draw: func(s *Screen) { s.Mute(); s.Print("a") }, want: ""},
		{name: "muted line", draw: func(s *Screen) { s.Mute(); s.Line("a") }, want: ""},
		{name: "muted paint", draw: func(s *Screen) { s.Mute(); s.Paint("a") }, want: "a"},
		{name: "raw lines", draw: func(s *Screen) { s.UseRawLines(); s.Line("a") }, want: "a\r\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			screen := NewScreen(&out)
			tc.draw(screen)
			require.Equal(t, tc.want, out.String())
			require.NoError(t, screen.Err())
		})
	}
}

func TestScreenKeepsWriteFailure(t *testing.T) {
	screen := NewScreen(failingWriter{})
	screen.Line("x")
	require.Error(t, screen.Err())
}
