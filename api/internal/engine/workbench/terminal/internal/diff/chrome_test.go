package diff

import (
	"image/color"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmitter_ModeToggleForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b[?2004h"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), "\x1b[?2004h")

	m.Write([]byte("\x1b[?2004l"))
	data, _ = e.Emit(m)
	assert.Contains(t, string(data), "\x1b[?2004l")
}

func TestEmitter_TitleChangeForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b]0;my-title\x07"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), "\x1b]2;my-title\x1b\\",
		"a title change must stream in the serializer's OSC 2 ST form")
	assert.NotContains(t, string(data), "\x1b]0;", "a title change must not emit an OSC 0 (which would clobber the icon)")
}

func TestEmitter_IconNameChangeForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b]1;my-icon\x07"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), "\x1b]1;my-icon\x1b\\",
		"a lone icon-name (OSC 1) change must stream in the serializer's OSC 1 ST form")
	assert.NotContains(t, string(data), "\x1b]0;", "an OSC 1 change must not emit an OSC 0 (which would clobber the title)")
}

func TestEmitter_TitleOnlyChangeDoesNotClobberIcon(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	m.Write([]byte("\x1b]1;my-icon\x07"))
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b]2;new-title\x07"))
	data, need := e.Emit(m)
	require.False(t, need)
	got := string(data)
	assert.Contains(t, got, "\x1b]2;new-title\x1b\\",
		"a title-only change must stream in the serializer's OSC 2 ST form")
	assert.NotContains(t, got, "\x1b]0;", "a title-only change must never emit an OSC 0 (it would clobber the icon)")
	assert.NotContains(t, got, "\x1b]1;", "the icon did not change, so no OSC 1 icon-name write should be emitted")
}

func TestEmitter_UnchangedChromeEmitsNothing(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	m.Write([]byte("\x1b[?2004h\x1b]0;t\x07"))
	e := New()
	e.Prime(m)
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Empty(t, data, "already-primed chrome must not re-emit")
}

func TestEmitter_AutowrapModeFlipForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b[?7l"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), "\x1b[?7l",
		"an autowrap (mode 7) flip must stream through writeModeDelta's extras path")
}

func TestEmitter_CursorVisibilityChangeForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b[?25l"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), ansi.ResetMode(ansi.DECMode(25)))
}

func TestEmitter_CursorStyleChangeForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	vm := asVT(t, m).Shadow()
	vm.CursorShapeSet = true
	vm.CursorShape = vt.CursorBar
	vm.CursorBlink = true
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), ansi.SetCursorStyle(5))
}

func TestEmitter_DefaultColorChangeForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)
	vm := asVT(t, m).Shadow()
	vm.SetDefaultColor(0, color.RGBA{R: 0xff, A: 0xff})
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), "\x1b]10;rgb:ffff/0000/0000\x1b\\")
}

func TestEmitter_ForegroundColorResetForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	vm := asVT(t, m).Shadow()
	vm.SetDefaultColor(0, color.RGBA{R: 0xff, A: 0xff})
	e.Prime(m)

	vm.Fg, vm.FgSet = nil, false
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), ansi.ResetForegroundColor, "fg set→unset must emit the OSC 110 reset")
}

func TestEmitter_BackgroundColorResetForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	vm := asVT(t, m).Shadow()
	vm.SetDefaultColor(1, color.RGBA{G: 0xff, A: 0xff})
	e.Prime(m)

	vm.Bg, vm.BgSet = nil, false
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), ansi.ResetBackgroundColor, "bg set→unset must emit the OSC 111 reset")
}

func TestEmitter_CursorColorResetForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	vm := asVT(t, m).Shadow()
	vm.SetDefaultColor(2, color.RGBA{B: 0xff, A: 0xff})
	e.Prime(m)

	vm.CursorColor, vm.CursorColorSet = nil, false
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), ansi.ResetCursorColor, "cursor-colour set→unset must emit the OSC 112 reset")
}

func TestEmitter_CursorShapeResetForwarded(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	vm := asVT(t, m).Shadow()
	vm.CursorShapeSet = true
	vm.CursorShape = vt.CursorBar
	vm.CursorBlink = true
	e := New()
	e.Prime(m)

	m.OnForegroundReset()
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), ansi.SetCursorStyle(0), "cursor-shape set→unset must emit the DECSCUSR default form")
}
