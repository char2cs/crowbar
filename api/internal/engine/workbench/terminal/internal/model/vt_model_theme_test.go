package model

import (
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/serialize"
)

func white() color.RGBA {
	return color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
}

func black() color.RGBA {
	return color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}
}

func queryReportedBackground(
	t *testing.T,
	m *vtModel,
) string {
	t.Helper()
	got := make(chan []byte, 4)
	m.SetResponseSink(func(p []byte) {
		got <- append([]byte(nil), p...)
	})
	m.Write([]byte("\x1b]11;?\x07"))
	return string(<-got)
}

func TestVtModel_SetDefaultColors_ReportedViaOSC11Query(t *testing.T) {
	tests := []struct {
		name  string
		apply func(m *vtModel)
		want  string
	}{
		{
			name:  "light theme reports a white background",
			apply: func(m *vtModel) { m.SetDefaultColors(white(), black()) },
			want:  "\x1b]11;rgb:ffff/ffff/ffff",
		},
		{
			name:  "dark theme reports a black background",
			apply: func(m *vtModel) { m.SetDefaultColors(black(), white()) },
			want:  "\x1b]11;rgb:0000/0000/0000",
		},
		{
			name: "nil colours leave the prior report unchanged",
			apply: func(m *vtModel) {
				m.SetDefaultColors(white(), black())
				m.SetDefaultColors(nil, nil)
			},
			want: "\x1b]11;rgb:ffff/ffff/ffff",
		},
		{
			name: "colours survive recreating the emulator",
			apply: func(m *vtModel) {
				m.SetDefaultColors(white(), black())
				m.recreateEmu(m.emu.Width(), m.emu.Height())
			},
			want: "rgb:ffff/ffff/ffff",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(20, 5, 100, emulator.NewVT)
			t.Cleanup(func() { m.Close() })

			tt.apply(m)

			assert.Contains(t, queryReportedBackground(t, m), tt.want)
		})
	}
}

func TestVtModel_SetDefaultColors_NotReEmittedInSerialize(t *testing.T) {
	tests := []struct {
		name    string
		notWant string
	}{
		{name: "background query", notWant: "\x1b]11;"},
		{name: "foreground query", notWant: "\x1b]10;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(20, 5, 100, emulator.NewVT)
			t.Cleanup(func() { m.Close() })
			m.SetDefaultColors(white(), black())

			out := string(serialize.VT(screenOf(m)))

			assert.False(t, strings.Contains(out, tt.notWant), "serialize re-emitted a default-colour set: %q", out)
		})
	}
}

func TestVtModel_ThemeNotify(t *testing.T) {
	tests := []struct {
		name  string
		steps func(m *vtModel)
		want  bool
	}{
		{name: "disabled before any subscription", steps: func(*vtModel) {}, want: false},
		{
			name:  "enabled by mode 2031 set",
			steps: func(m *vtModel) { m.Write([]byte("\x1b[?2031h")) },
			want:  true,
		},
		{
			name: "disabled by mode 2031 reset",
			steps: func(m *vtModel) {
				m.Write([]byte("\x1b[?2031h"))
				m.Write([]byte("\x1b[?2031l"))
			},
			want: false,
		},
		{
			name: "cleared on foreground reset",
			steps: func(m *vtModel) {
				m.Write([]byte("\x1b[?2031h"))
				m.OnForegroundReset()
			},
			want: false,
		},
		{
			name: "survives recreating the emulator",
			steps: func(m *vtModel) {
				m.Write([]byte("\x1b[?2031h"))
				m.recreateEmu(m.emu.Width(), m.emu.Height())
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newVTModel(20, 5, 100, emulator.NewVT)
			t.Cleanup(func() { m.Close() })

			tt.steps(m)

			assert.Equal(t, tt.want, m.ThemeNotifyEnabled())
		})
	}
}
