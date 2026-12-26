package diff

import (
	"image/color"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
)

func TestDiffer_ForwardsChromeChanges(t *testing.T) {
	tests := []struct {
		name      string
		before    func(m screen.Screen)
		act       func(m screen.Screen)
		want      []string
		notWant   []string
		wantEmpty bool
	}{
		{
			name: "mode toggle on",
			act:  writing("\x1b[?2004h"),
			want: []string{"\x1b[?2004h"},
		},
		{
			name:   "mode toggle off",
			before: writing("\x1b[?2004h"),
			act:    writing("\x1b[?2004l"),
			want:   []string{"\x1b[?2004l"},
		},
		{
			name:    "title change uses OSC 2 and never OSC 0",
			act:     writing("\x1b]0;my-title\x07"),
			want:    []string{"\x1b]2;my-title\x1b\\"},
			notWant: []string{"\x1b]0;"},
		},
		{
			name:    "icon name change uses OSC 1 and never OSC 0",
			act:     writing("\x1b]1;my-icon\x07"),
			want:    []string{"\x1b]1;my-icon\x1b\\"},
			notWant: []string{"\x1b]0;"},
		},
		{
			name:    "title only change leaves the icon alone",
			before:  writing("\x1b]1;my-icon\x07"),
			act:     writing("\x1b]2;new-title\x07"),
			want:    []string{"\x1b]2;new-title\x1b\\"},
			notWant: []string{"\x1b]0;", "\x1b]1;"},
		},
		{
			name:      "unchanged chrome emits nothing",
			before:    writing("\x1b[?2004h\x1b]0;t\x07"),
			act:       func(screen.Screen) {},
			wantEmpty: true,
		},
		{
			name: "autowrap flip",
			act:  writing("\x1b[?7l"),
			want: []string{"\x1b[?7l"},
		},
		{
			name: "cursor visibility",
			act:  writing("\x1b[?25l"),
			want: []string{ansi.ResetMode(ansi.DECMode(25))},
		},
		{
			name: "cursor style",
			act: func(m screen.Screen) {
				vm := shadowOf(m)
				vm.CursorShapeSet = true
				vm.CursorShape = vt.CursorBar
				vm.CursorBlink = true
			},
			want: []string{ansi.SetCursorStyle(5)},
		},
		{
			name: "default foreground colour",
			act: func(m screen.Screen) {
				shadowOf(m).SetDefaultColor(0, color.RGBA{R: 0xff, A: 0xff})
			},
			want: []string{"\x1b]10;rgb:ffff/0000/0000\x1b\\"},
		},
		{
			name: "foreground colour reset",
			before: func(m screen.Screen) {
				shadowOf(m).SetDefaultColor(0, color.RGBA{R: 0xff, A: 0xff})
			},
			act: func(m screen.Screen) {
				vm := shadowOf(m)
				vm.Fg, vm.FgSet = nil, false
			},
			want: []string{ansi.ResetForegroundColor},
		},
		{
			name: "background colour reset",
			before: func(m screen.Screen) {
				shadowOf(m).SetDefaultColor(1, color.RGBA{G: 0xff, A: 0xff})
			},
			act: func(m screen.Screen) {
				vm := shadowOf(m)
				vm.Bg, vm.BgSet = nil, false
			},
			want: []string{ansi.ResetBackgroundColor},
		},
		{
			name: "cursor colour reset",
			before: func(m screen.Screen) {
				shadowOf(m).SetDefaultColor(2, color.RGBA{B: 0xff, A: 0xff})
			},
			act: func(m screen.Screen) {
				vm := shadowOf(m)
				vm.CursorColor, vm.CursorColorSet = nil, false
			},
			want: []string{ansi.ResetCursorColor},
		},
		{
			name: "cursor shape reset",
			before: func(m screen.Screen) {
				vm := shadowOf(m)
				vm.CursorShapeSet = true
				vm.CursorShape = vt.CursorBar
				vm.CursorBlink = true
			},
			act:  func(m screen.Screen) { m.OnForegroundReset() },
			want: []string{ansi.SetCursorStyle(0)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newTestModel(t, 10, 3)
			stepOrSkip(tt.before)(m)
			e := New()
			e.Prime(m)

			tt.act(m)
			data, need := e.Emit(m)

			require.False(t, need)
			assert.Equal(t, tt.wantEmpty, len(data) == 0)
			assertContainsAll(t, string(data), tt.want)
			assertContainsNone(t, string(data), tt.notWant)
		})
	}
}

func writing(
	seq string,
) func(screen.Screen) {
	return func(m screen.Screen) { m.Write([]byte(seq)) }
}

func shadowOf(
	m screen.Screen,
) *decmode.State {
	observed, ok := m.Input.(capability.Observed)
	if !ok {
		return nil
	}
	return observed.Shadow()
}

func assertContainsAll(
	t *testing.T,
	data string,
	wants []string,
) {
	t.Helper()
	for _, want := range wants {
		assert.Contains(t, data, want)
	}
}

func assertContainsNone(
	t *testing.T,
	data string,
	notWants []string,
) {
	t.Helper()
	for _, notWant := range notWants {
		assert.NotContains(t, data, notWant)
	}
}

func stepOrSkip(
	step func(screen.Screen),
) func(screen.Screen) {
	if step == nil {
		return func(screen.Screen) {}
	}
	return step
}
