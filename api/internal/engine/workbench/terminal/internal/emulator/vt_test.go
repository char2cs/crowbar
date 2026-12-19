package emulator

import (
	"testing"

	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewVT(t *testing.T) {
	tests := []struct {
		name       string
		scrollback int
		wantLines  int
	}{
		{name: "scrollback kept", scrollback: 100, wantLines: 3},
		{name: "no scrollback configured still works", scrollback: 0, wantLines: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emu := NewVT(10, 2, vt.Callbacks{}, tt.scrollback)
			t.Cleanup(emu.Close)
			emu.Write([]byte("one\r\ntwo\r\nthree\r\nfour\r\nfive\r\n"))
			assert.Equal(t, 10, emu.Width())
			assert.Equal(t, 2, emu.Height())
			if tt.scrollback > 0 {
				assert.GreaterOrEqual(t, emu.ScrollbackLen(), tt.wantLines)
			}
		})
	}
}

func TestNewVT_DeliversDeviceReplies(t *testing.T) {
	emu := NewVT(10, 2, vt.Callbacks{}, 10)
	t.Cleanup(emu.Close)
	got := make(chan []byte, 4)
	emu.SetResponseSink(func(p []byte) { got <- p })
	emu.Write([]byte("\x1b[6n"))
	reply := <-got
	require.NotEmpty(t, reply)
	assert.Contains(t, string(reply), "R")
}
