package serialize

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
)

func serialize(
	m *vtModel,
) string {
	return string(serializeVT(terminalModelOf(m)))
}

func TestSerializePreambleAlwaysSoftResetsAndForcesAutowrap(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	out := serialize(m)
	want := decstr + ansi.SetMode(ansi.DECMode(7))
	if !strings.HasPrefix(out, want) {
		t.Fatalf("payload does not start with DECSTR + ?7h: %q", out[:min(len(out), 16)])
	}
	if !strings.HasSuffix(out, ansi.ResetStyle) {
		t.Fatal("payload does not end in ground-state SGR reset")
	}
}

func TestSerializeDefaultColors(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.shadow.setDefaultColor(0, color.RGBA{R: 0xff, A: 0xff})
	m.shadow.setDefaultColor(1, color.RGBA{G: 0xff, A: 0xff})
	m.shadow.setDefaultColor(2, color.RGBA{B: 0xff, A: 0xff})
	out := serialize(m)
	for _, want := range []string{
		"\x1b]10;rgb:ffff/0000/0000\x1b\\",
		"\x1b]11;rgb:0000/ffff/0000\x1b\\",
		"\x1b]12;rgb:0000/0000/ffff\x1b\\",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("payload missing color OSC %q", want)
		}
	}
}

func TestSerializeAltScreenEntersAndGates(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.Write([]byte("primary line\r\n"))
	m.Write([]byte("\x1b[?1049h"))
	out := serialize(m)
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(1049))) {
		t.Fatal("alt-screen enter not emitted")
	}
}

func TestSerializeScrollbackEmittedWhenPrimary(t *testing.T) {
	m := newVTModel(20, 4, 100, newVTEmu)
	for i := 0; i < 12; i++ {
		m.Write([]byte(fmt.Sprintf("row%d\r\n", i)))
	}
	if m.emu.ScrollbackLen() == 0 {
		t.Fatal("test setup did not produce scrollback")
	}
	out := serialize(m)
	if !strings.Contains(out, "row0") {
		t.Fatal("oldest scrollback line not serialized")
	}
}

func TestSerializeModesAndAutowrapReset(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.shadow.modes[1000] = true
	m.shadow.modes[1006] = true
	m.shadow.modes[7] = false
	out := serialize(m)
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(1000))) {
		t.Fatal("mode 1000 not emitted")
	}
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(1006))) {
		t.Fatal("mode 1006 not emitted")
	}
	if !strings.Contains(out, ansi.ResetMode(ansi.DECMode(7))) {
		t.Fatal("autowrap reset not emitted")
	}
}

func TestSerializeAutowrapEnabledOmitsReset(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.shadow.modes[7] = true
	out := serialize(m)
	if strings.Contains(out, ansi.ResetMode(ansi.DECMode(7))) {
		t.Fatal("autowrap reset emitted despite autowrap on")
	}
}

func TestSerializeScrollRegion(t *testing.T) {
	m := newVTModel(20, 6, 100, newVTEmu)
	m.shadow.scrollRegionSet = true
	m.shadow.scrollTop, m.shadow.scrollBottom = 2, 4
	out := serialize(m)
	if !strings.Contains(out, ansi.SetTopBottomMargins(2, 4)) {
		t.Fatal("DECSTBM not emitted for partial region")
	}
}

func TestSerializeFullScreenRegionSkipped(t *testing.T) {
	m := newVTModel(20, 6, 100, newVTEmu)
	m.shadow.scrollRegionSet = true
	m.shadow.scrollTop, m.shadow.scrollBottom = 1, 6
	out := serialize(m)
	if strings.Contains(out, ansi.SetTopBottomMargins(1, 6)) {
		t.Fatal("DECSTBM emitted for full-screen region")
	}
}

func TestSerializeCursorAbsolute(t *testing.T) {
	m := newVTModel(20, 6, 100, newVTEmu)
	m.Write([]byte("\x1b[3;5H"))
	out := serialize(m)
	if !strings.Contains(out, ansi.CursorPosition(5, 3)) {
		t.Fatalf("absolute CUP not emitted: %q", out)
	}
}

func TestSerializeCursorOriginRelative(t *testing.T) {
	m := newVTModel(20, 6, 100, newVTEmu)
	m.Write([]byte("\x1b[4;5H"))
	m.shadow.modes[6] = true
	m.shadow.scrollRegionSet = true
	m.shadow.scrollTop, m.shadow.scrollBottom = 2, 6
	out := serialize(m)
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(6))) {
		t.Fatal("origin mode not emitted")
	}
	if !strings.Contains(out, ansi.CursorPosition(5, 3)) {
		t.Fatalf("region-relative CUP not emitted: %q", out)
	}
}

func TestSerializeOriginModeByteOrderAndDecode(t *testing.T) {
	const cols, rows = 20, 6
	m := newVTModel(cols, rows, 100, newVTEmu)
	m.Write([]byte("MARKER"))
	m.Write([]byte("\x1b[2;6r"))
	m.Write([]byte("\x1b[?6h"))
	m.Write([]byte("\x1b[3;5H"))

	if !m.shadow.modes[6] {
		t.Fatal("setup: origin mode not recorded in shadow")
	}
	if pos := m.emu.CursorPosition(); pos.X != 4 || pos.Y != 3 {
		t.Fatalf("setup: model cursor = %v, want {4,3}", pos)
	}

	out := serialize(m)

	marker := strings.Index(out, "MARKER")
	decstbm := strings.Index(out, ansi.SetTopBottomMargins(2, 6))
	originSet := strings.Index(out, ansi.SetMode(ansi.DECMode(6)))
	cup := strings.Index(out, "\x1b[3;5H")
	for name, idx := range map[string]int{
		"MARKER": marker, "DECSTBM": decstbm, "?6h": originSet, "CUP": cup,
	} {
		if idx < 0 {
			t.Fatalf("payload missing %s: %q", name, out)
		}
	}
	inOrder := marker < decstbm && decstbm < originSet && originSet < cup
	if !inOrder {
		t.Fatalf("byte order violated: MARKER@%d DECSTBM@%d ?6h@%d CUP@%d\npayload=%q",
			marker, decstbm, originSet, cup, out)
	}

	fresh := vt.NewEmulator(cols, rows)
	if _, err := fresh.Write([]byte(out)); err != nil {
		t.Fatalf("fresh emulator write: %v", err)
	}
	if want, got := m.emu.CursorPosition(), fresh.CursorPosition(); want != got {
		t.Fatalf("origin-mode cursor decoded to %v, want model %v (ordering regression?)", got, want)
	}
}

func TestSerializeCursorShapeAndVisibility(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.shadow.cursorShapeSet = true
	m.shadow.cursorShape = vt.CursorBar
	m.shadow.cursorBlink = true
	m.shadow.cursorVisible = false
	out := serialize(m)
	if !strings.Contains(out, ansi.SetCursorStyle(5)) {
		t.Fatal("DECSCUSR bar-blink not emitted")
	}
	if !strings.Contains(out, ansi.ResetMode(ansi.DECMode(25))) {
		t.Fatal("cursor-hidden DECTCEM not emitted")
	}
}

func TestSerializeCursorVisibleEmitted(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	out := serialize(m)
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(25))) {
		t.Fatal("cursor-visible DECTCEM not emitted")
	}
}

func TestSerializeTitleAndIconSanitized(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.shadow.iconName = "ic\x07on"
	m.shadow.title = "ti\x1b[31mtle"
	out := serialize(m)
	if !strings.Contains(out, "\x1b]1;icon\x1b\\") {
		t.Fatalf("sanitized icon OSC missing: %q", out)
	}
	if !strings.Contains(out, "\x1b]2;ti[31mtle\x1b\\") {
		t.Fatalf("sanitized title OSC missing: %q", out)
	}
}

func TestSerializeOmitsEmptyTitle(t *testing.T) {
	m := newVTModel(20, 5, 100, newVTEmu)
	m.shadow.title = "\x1b\x07"
	out := serialize(m)
	if strings.Contains(out, "\x1b]2;") {
		t.Fatal("empty title still emitted an OSC 2")
	}
}

func assertDesignations(
	t *testing.T,
	out string,
	want []string,
) {
	t.Helper()
	for _, d := range want {
		if !strings.Contains(out, d) {
			t.Fatalf("designation %q missing", d)
		}
	}
}

func assertLockingShift(
	t *testing.T,
	out string,
	wantShift string,
) {
	t.Helper()
	if wantShift == "" {
		if strings.Contains(out, "\x0e") || strings.Contains(out, "\x0f") {
			t.Fatal("unexpected locking shift emitted")
		}
		return
	}
	if !strings.Contains(out, wantShift) {
		t.Fatalf("locking shift %q missing", wantShift)
	}
}

func TestSerializeCharset(t *testing.T) {
	cases := []struct {
		name      string
		g0, g1    byte
		glLock    int
		wantDesig []string
		wantShift string
	}{
		{"g0 special no shift", '0', 'B', 0, []string{"\x1b(0"}, ""},
		{"g1 special locks SI", 'B', '0', 0, []string{"\x1b)0"}, "\x0f"},
		{"locking shift SO", 'B', '0', 1, []string{"\x1b)0"}, "\x0e"},
		{"default none", 'B', 'B', 0, nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newVTModel(20, 5, 100, newVTEmu)
			m.shadow.g0, m.shadow.g1, m.shadow.glLock = tc.g0, tc.g1, tc.glLock
			out := serialize(m)
			assertDesignations(t, out, tc.wantDesig)
			assertLockingShift(t, out, tc.wantShift)
		})
	}
}

func TestSerializeForeignModelYieldsNothing(t *testing.T) {
	if got := serializeVT(TerminalModel{Input: foreignInput{}}); got != nil {
		t.Fatalf("Serialize of a foreign model = %q, want nil", got)
	}
}

type foreignInput struct{}

func (foreignInput) Write([]byte) {}

func (foreignInput) Resize(
	int,
	int,
) {
}

func (foreignInput) OnForegroundReset() {}

func TestFormatColor(t *testing.T) {
	got := formatColor(color.RGBA{R: 0xff, G: 0x00, B: 0x80, A: 0xff})
	if got != "rgb:ffff/0000/8080" {
		t.Fatalf("formatColor = %q", got)
	}
}

func TestCursorStyleCode(t *testing.T) {
	cases := []struct {
		name  string
		shape vt.CursorStyle
		blink bool
		want  int
	}{
		{"block blinking", vt.CursorBlock, true, 1},
		{"block steady", vt.CursorBlock, false, 2},
		{"underline blinking", vt.CursorUnderline, true, 3},
		{"underline steady", vt.CursorUnderline, false, 4},
		{"bar blinking", vt.CursorBar, true, 5},
		{"bar steady", vt.CursorBar, false, 6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertCursorStyleCode(t, &shadowState{cursorShape: tc.shape, cursorBlink: tc.blink}, tc.want)
		})
	}
}

func assertCursorStyleCode(
	t *testing.T,
	sh *shadowState,
	want int,
) {
	t.Helper()
	if got := cursorStyleCode(sh); got != want {
		t.Fatalf("cursorStyleCode(%v,%v) = %d, want %d", sh.cursorShape, sh.cursorBlink, got, want)
	}
}

func assertSanitized(
	t *testing.T,
	in string,
	want string,
) {
	t.Helper()
	if got := sanitizeOSCText(in); got != want {
		t.Fatalf("sanitizeOSCText(%q) = %q, want %q", in, got, want)
	}
}

func TestSanitizeOSCText(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"drop esc", "ab\x1bc", "abc"},
		{"drop bel", "a\x07b", "ab"},
		{"drop del", "a\x7fb", "ab"},
		{"drop c1", "a\u009cb", "ab"},
		{"keep utf8", "héllo", "héllo"},
		{"invalid utf8 byte dropped", string([]byte{0xff, 'a'}), "a"},
		{"truncated multibyte lead dropped", string([]byte{0xe2, 'a'}), "a"},
		{"genuine replacement char kept", "�a", "�a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertSanitized(t, tc.in, tc.want) })
	}

	t.Run("caps at max runes", func(t *testing.T) {
		got := sanitizeOSCText(strings.Repeat("x", maxOSCTextRunes+50))
		if len([]rune(got)) != maxOSCTextRunes {
			t.Fatalf("len = %d, want %d", len([]rune(got)), maxOSCTextRunes)
		}
	})
}

func TestRoundTripThroughXVT(t *testing.T) {
	const cols, rows = 40, 10
	m, s := New(cols, rows, 1000)

	var in []byte
	for i := 0; i < 18; i++ {
		in = append(in, []byte(fmt.Sprintf("history line %d\r\n", i))...)
	}
	in = append(in, []byte("\x1b[31mRED\x1b[m and plain text")...)
	in = append(in, []byte("\x1b[?1000h\x1b[?2004h")...)
	in = append(in, []byte("\x1b[4;3H")...)
	m.Write(in)

	payload := s.Serialize(m)

	modes := map[int]bool{}
	fresh := vt.NewEmulator(cols, rows)
	fresh.SetScrollbackSize(1000)
	fresh.SetCallbacks(vt.Callbacks{
		EnableMode: func(md ansi.Mode) {
			if dm, ok := md.(ansi.DECMode); ok {
				modes[dm.Mode()] = true
			}
		},
		DisableMode: func(md ansi.Mode) {
			if dm, ok := md.(ansi.DECMode); ok {
				modes[dm.Mode()] = false
			}
		},
	})
	if _, err := fresh.Write(payload); err != nil {
		t.Fatalf("fresh emulator write: %v", err)
	}

	vm := vtOf(m)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			want := vm.emu.CellAt(x, y)
			got := fresh.CellAt(x, y)
			assertCellEqual(t, x, y, want, got)
		}
	}

	sbLen := vm.emu.ScrollbackLen()
	if sbLen == 0 {
		t.Fatal("setup produced no scrollback; round-trip cannot guard the scrollback flow")
	}
	if got := fresh.ScrollbackLen(); got != sbLen {
		t.Fatalf("scrollback depth mismatch: model %d, fresh %d (boundary/drop regression; "+
			"total physical lines must be ScrollbackLen()+rows=%d)", sbLen, got, sbLen+rows)
	}
	for y := 0; y < sbLen; y++ {
		want := vm.emu.ScrollbackLine(y)
		got := fresh.Scrollback().Line(y)
		for x := 0; x < cols; x++ {
			assertCellEqual(t, x, y, lineCellAt(want, x), lineCellAt(got, x))
		}
	}
	if c := cellContent(lineCellAt(vm.emu.ScrollbackLine(0), 0)); c != "h" {
		t.Fatalf("oldest scrollback line does not start with %q (history line 0): got %q", "h", c)
	}

	if want, got := vm.emu.CursorPosition(), fresh.CursorPosition(); want != got {
		t.Fatalf("cursor mismatch: model %v, fresh %v", want, got)
	}
	if !modes[1000] {
		t.Error("mouse mode ?1000 not restored in fresh emulator")
	}
	if !modes[2004] {
		t.Error("bracketed-paste ?2004 not restored in fresh emulator")
	}
}

func lineCellAt(
	l uv.Line,
	x int,
) *uv.Cell {
	if x < 0 || x >= len(l) {
		return nil
	}
	return &l[x]
}

func TestSerialize_SoftWrappedURLIsUnbroken(t *testing.T) {
	m, s := New(40, 6, 100)
	t.Cleanup(m.Close)
	m.Write([]byte("see " + wrapTestURL))

	assert.Contains(t, string(s.Serialize(m)), wrapTestURL)
}

func TestSerialize_ProgramHardBreakStaysBroken(t *testing.T) {
	m, s := New(40, 6, 100)
	t.Cleanup(m.Close)
	m.Write([]byte("see " + wrapTestURL[:36] + "\r\n" + wrapTestURL[36:]))

	payload := string(s.Serialize(m))
	assert.Contains(t, payload, wrapTestURL[:36]+"\r\n"+wrapTestURL[36:])
	assert.NotContains(t, payload, wrapTestURL)
}

func assertCellEqual(
	t *testing.T,
	x int,
	y int,
	want *uv.Cell,
	got *uv.Cell,
) {
	t.Helper()
	wc, gc := cellContent(want), cellContent(got)
	if wc != gc {
		t.Fatalf("cell (%d,%d) content: model %q, fresh %q", x, y, wc, gc)
	}
	if want == nil || got == nil {
		return
	}
	if !want.Style.Equal(&got.Style) {
		t.Fatalf("cell (%d,%d) style: model %+v, fresh %+v", x, y, want.Style, got.Style)
	}
}

func cellContent(
	c *uv.Cell,
) string {
	if c == nil || c.Content == "" {
		return " "
	}
	return c.Content
}

const (
	setDECCKM   = "\x1b[?1h"
	resetDECCKM = "\x1b[?1l"
	deckpamSeq  = "\x1b="
)

func TestRegression_SerializeReassertsDECCKM(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte(setDECCKM))
	out := serialize(m)
	if !strings.Contains(out, setDECCKM) {
		t.Fatalf("re-attach redraw dropped DECCKM (?1h); arrows would emit CSI, breaking history: %q", out)
	}
}

func TestRegression_SerializeOmitsDECCKMWhenOff(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte(setDECCKM))
	m.Write([]byte(resetDECCKM))
	out := serialize(m)
	if strings.Contains(out, setDECCKM) {
		t.Fatalf("re-attach redraw emitted ?1h despite a clean ?1l state: %q", out)
	}
}

func TestRegression_SerializeReassertsApplicationKeypad(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte(deckpamSeq))
	if !m.shadow.keypadApplication {
		t.Fatal("ESC = did not set keypadApplication shadow flag")
	}
	out := serialize(m)
	if !strings.Contains(out, deckpamSeq) {
		t.Fatalf("re-attach redraw dropped application keypad (ESC =): %q", out)
	}
	if strings.Contains(out, ansi.SetMode(ansi.DECMode(66))) {
		t.Fatal("application keypad must be re-emitted as ESC =, never as DECSET ?66h")
	}
}

func TestRegression_SerializeOmitsKeypadWhenNumeric(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte(deckpamSeq))
	m.Write([]byte("\x1b>"))
	if m.shadow.keypadApplication {
		t.Fatal("ESC > did not clear keypadApplication shadow flag")
	}
	out := serialize(m)
	if strings.Contains(out, deckpamSeq) {
		t.Fatalf("re-attach redraw emitted ESC = despite numeric keypad: %q", out)
	}
}

func TestRegression_SerializeScrollRegionAndCursorBytes(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte("\x1b[2;20r"))
	m.Write([]byte("\x1b[23;7H"))
	out := serialize(m)

	wantRegion := ansi.SetTopBottomMargins(2, 20)
	wantCUP := ansi.CursorPosition(7, 23)
	if !strings.Contains(out, wantRegion) {
		t.Fatalf("redraw missing DECSTBM %q: %q", wantRegion, out)
	}
	if !strings.Contains(out, wantCUP) {
		t.Fatalf("redraw missing final CUP %q: %q", wantCUP, out)
	}
	if strings.Index(out, wantRegion) > strings.LastIndex(out, wantCUP) {
		t.Fatal("DECSTBM must be emitted before the final CUP, or the cursor lands at home")
	}
}

func TestRegression_SerializeScrollRegionResetAfterResize(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte("\x1b[2;20r"))
	if !m.shadow.scrollRegionSet {
		t.Fatal("test setup: DECSTBM was not tracked")
	}
	m.Resize(80, 30)
	if m.shadow.scrollRegionSet {
		t.Fatal("Resize did not clear the stale shadow scroll region")
	}
	out := serialize(m)
	if strings.Contains(out, ansi.SetTopBottomMargins(2, 20)) {
		t.Fatalf("redraw re-emitted a stale DECSTBM after resize: %q", out)
	}
}

func TestRegression_SerializeStateResetAfterRIS(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte("\x1b[2;20r"))
	m.Write([]byte("\x1b(0"))
	m.Write([]byte(deckpamSeq))
	m.Write([]byte("\x1bc"))

	risLeftover := m.shadow.scrollRegionSet || m.shadow.keypadApplication
	if risLeftover || m.shadow.g0 != 'B' {
		t.Fatalf("RIS did not clear un-surfaced shadow state: region=%v g0=%q keypad=%v",
			m.shadow.scrollRegionSet, string(rune(m.shadow.g0)), m.shadow.keypadApplication)
	}
	out := serialize(m)
	if strings.Contains(out, ansi.SetTopBottomMargins(2, 20)) {
		t.Fatalf("redraw re-emitted a stale DECSTBM after RIS: %q", out)
	}
	if strings.Contains(out, deckpamSeq) {
		t.Fatalf("redraw re-emitted stale application keypad after RIS: %q", out)
	}
}

func TestRegression_SerializeKeepsKeypadAfterRISInSameChunk(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte("\x1bc\x1b="))
	if !m.shadow.keypadApplication {
		t.Fatal("application keypad set after a same-chunk RIS was clobbered by applyRIS")
	}
	out := serialize(m)
	if !strings.Contains(out, deckpamSeq) {
		t.Fatalf("re-attach redraw dropped application keypad set after a same-chunk RIS: %q", out)
	}
}

func TestSerializeReconcilesAltDesyncSetsDegraded(t *testing.T) {
	m, s := New(20, 5, 100)
	vm := vtOf(m)

	vm.shadow.altScreen = true
	if vm.Degraded() {
		t.Fatal("model must not be degraded before the desync is observed")
	}

	_ = s.Serialize(m)

	if !vm.Degraded() {
		t.Fatal("alt-screen shadow desync must set Degraded()")
	}
	if vm.shadow.altScreen {
		t.Fatal("shadow.altScreen must be reconciled to the emulator value (primary)")
	}

	_ = s.Serialize(m)
	if vm.shadow.altScreen {
		t.Fatal("reconciled shadow must stay consistent across serializes")
	}

	vm.shadow.altScreen = true
	_ = s.Serialize(m)
	if vm.shadow.altScreen {
		t.Fatal("second desync must also reconcile the shadow to the emulator")
	}
	if !vm.Degraded() {
		t.Fatal("Degraded() must remain sticky after a second desync")
	}
}

func TestRoundTripScrollbackWithTrailingBlankRows(t *testing.T) {
	const cols, rows = 20, 6
	m, s := New(cols, rows, 1000)
	vm := vtOf(m)

	var in []byte
	for i := 0; i < 14; i++ {
		in = append(in, []byte(fmt.Sprintf("history %d\r\n", i))...)
	}
	in = append(in, []byte("\x1b[2J\x1b[H")...)
	in = append(in, []byte("top one\r\ntop two")...)
	m.Write(in)

	if y := vm.emu.CursorPosition().Y; y >= rows-1 {
		t.Fatalf("setup: cursor row %d is not above the bottom row %d", y, rows-1)
	}
	sbLen := vm.emu.ScrollbackLen()
	if sbLen == 0 {
		t.Fatal("setup produced no scrollback; the trailing-blank-row guard is vacuous")
	}

	payload := s.Serialize(m)

	fresh := vt.NewEmulator(cols, rows)
	fresh.SetScrollbackSize(1000)
	if _, err := fresh.Write(payload); err != nil {
		t.Fatalf("fresh emulator write: %v", err)
	}
	if got := fresh.ScrollbackLen(); got != sbLen {
		t.Fatalf("scrollback depth mismatch: model %d, fresh %d — trailing blank grid rows "+
			"were under-padded (the grid must always emit all %d rows)", sbLen, got, rows)
	}
}
