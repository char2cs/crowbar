package serialize

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/vtscreen"
)

func serialize(
	m screen.Screen,
) string {
	return string(VT(m))
}

func observed(
	m screen.Screen,
) capability.Observed {
	o, _ := m.Input.(capability.Observed)
	return o
}

func shadowOf(
	m screen.Screen,
) *decmode.State {
	return observed(m).Shadow()
}

func emuOf(
	m screen.Screen,
) emulator.Emulator {
	return observed(m).Emulator()
}

func degraded(
	m screen.Screen,
) bool {
	health, ok := m.Input.(capability.Health)
	return ok && health.Degraded()
}

func TestSerializePreambleAlwaysSoftResetsAndForcesAutowrap(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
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
	m := vtscreen.New(20, 5, 100)
	shadowOf(m).SetDefaultColor(0, color.RGBA{R: 0xff, A: 0xff})
	shadowOf(m).SetDefaultColor(1, color.RGBA{G: 0xff, A: 0xff})
	shadowOf(m).SetDefaultColor(2, color.RGBA{B: 0xff, A: 0xff})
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
	m := vtscreen.New(20, 5, 100)
	m.Write([]byte("primary line\r\n"))
	m.Write([]byte("\x1b[?1049h"))
	out := serialize(m)
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(1049))) {
		t.Fatal("alt-screen enter not emitted")
	}
}

func TestSerializeScrollbackEmittedWhenPrimary(t *testing.T) {
	m := vtscreen.New(20, 4, 100)
	for i := 0; i < 12; i++ {
		m.Write([]byte(fmt.Sprintf("row%d\r\n", i)))
	}
	if emuOf(m).ScrollbackLen() == 0 {
		t.Fatal("test setup did not produce scrollback")
	}
	out := serialize(m)
	if !strings.Contains(out, "row0") {
		t.Fatal("oldest scrollback line not serialized")
	}
}

func TestSerializeModesAndAutowrapReset(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
	shadowOf(m).Modes[1000] = true
	shadowOf(m).Modes[1006] = true
	shadowOf(m).Modes[7] = false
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
	m := vtscreen.New(20, 5, 100)
	shadowOf(m).Modes[7] = true
	out := serialize(m)
	if strings.Contains(out, ansi.ResetMode(ansi.DECMode(7))) {
		t.Fatal("autowrap reset emitted despite autowrap on")
	}
}

func TestSerializeScrollRegion(t *testing.T) {
	m := vtscreen.New(20, 6, 100)
	shadowOf(m).ScrollRegionSet = true
	shadowOf(m).ScrollTop, shadowOf(m).ScrollBottom = 2, 4
	out := serialize(m)
	if !strings.Contains(out, ansi.SetTopBottomMargins(2, 4)) {
		t.Fatal("DECSTBM not emitted for partial region")
	}
}

func TestSerializeFullScreenRegionSkipped(t *testing.T) {
	m := vtscreen.New(20, 6, 100)
	shadowOf(m).ScrollRegionSet = true
	shadowOf(m).ScrollTop, shadowOf(m).ScrollBottom = 1, 6
	out := serialize(m)
	if strings.Contains(out, ansi.SetTopBottomMargins(1, 6)) {
		t.Fatal("DECSTBM emitted for full-screen region")
	}
}

func TestSerializeCursorAbsolute(t *testing.T) {
	m := vtscreen.New(20, 6, 100)
	m.Write([]byte("\x1b[3;5H"))
	out := serialize(m)
	if !strings.Contains(out, ansi.CursorPosition(5, 3)) {
		t.Fatalf("absolute CUP not emitted: %q", out)
	}
}

func TestSerializeCursorOriginRelative(t *testing.T) {
	m := vtscreen.New(20, 6, 100)
	m.Write([]byte("\x1b[4;5H"))
	shadowOf(m).Modes[6] = true
	shadowOf(m).ScrollRegionSet = true
	shadowOf(m).ScrollTop, shadowOf(m).ScrollBottom = 2, 6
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
	m := vtscreen.New(cols, rows, 100)
	m.Write([]byte("MARKER"))
	m.Write([]byte("\x1b[2;6r"))
	m.Write([]byte("\x1b[?6h"))
	m.Write([]byte("\x1b[3;5H"))

	if !shadowOf(m).Modes[6] {
		t.Fatal("setup: origin mode not recorded in shadow")
	}
	if pos := emuOf(m).CursorPosition(); pos.X != 4 || pos.Y != 3 {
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
	if want, got := emuOf(m).CursorPosition(), fresh.CursorPosition(); want != got {
		t.Fatalf("origin-mode cursor decoded to %v, want model %v (ordering regression?)", got, want)
	}
}

func TestSerializeCursorShapeAndVisibility(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
	shadowOf(m).CursorShapeSet = true
	shadowOf(m).CursorShape = vt.CursorBar
	shadowOf(m).CursorBlink = true
	shadowOf(m).CursorVisible = false
	out := serialize(m)
	if !strings.Contains(out, ansi.SetCursorStyle(5)) {
		t.Fatal("DECSCUSR bar-blink not emitted")
	}
	if !strings.Contains(out, ansi.ResetMode(ansi.DECMode(25))) {
		t.Fatal("cursor-hidden DECTCEM not emitted")
	}
}

func TestSerializeCursorVisibleEmitted(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
	out := serialize(m)
	if !strings.Contains(out, ansi.SetMode(ansi.DECMode(25))) {
		t.Fatal("cursor-visible DECTCEM not emitted")
	}
}

func TestSerializeTitleAndIconSanitized(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
	shadowOf(m).IconName = "ic\x07on"
	shadowOf(m).Title = "ti\x1b[31mtle"
	out := serialize(m)
	if !strings.Contains(out, "\x1b]1;icon\x1b\\") {
		t.Fatalf("sanitized icon OSC missing: %q", out)
	}
	if !strings.Contains(out, "\x1b]2;ti[31mtle\x1b\\") {
		t.Fatalf("sanitized title OSC missing: %q", out)
	}
}

func TestSerializeOmitsEmptyTitle(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
	shadowOf(m).Title = "\x1b\x07"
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
			m := vtscreen.New(20, 5, 100)
			shadowOf(m).G0, shadowOf(m).G1, shadowOf(m).GlLock = tc.g0, tc.g1, tc.glLock
			out := serialize(m)
			assertDesignations(t, out, tc.wantDesig)
			assertLockingShift(t, out, tc.wantShift)
		})
	}
}

func TestSerializeForeignModelYieldsNothing(t *testing.T) {
	if got := VT(screen.Screen{Input: foreignInput{}}); got != nil {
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

func TestRoundTripThroughXVT(t *testing.T) {
	const cols, rows = 40, 10
	m := vtscreen.New(cols, rows, 1000)
	s := Func(VT)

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

	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			want := emuOf(m).CellAt(x, y)
			got := fresh.CellAt(x, y)
			assertCellEqual(t, x, y, want, got)
		}
	}

	sbLen := emuOf(m).ScrollbackLen()
	if sbLen == 0 {
		t.Fatal("setup produced no scrollback; round-trip cannot guard the scrollback flow")
	}
	if got := fresh.ScrollbackLen(); got != sbLen {
		t.Fatalf("scrollback depth mismatch: model %d, fresh %d (boundary/drop regression; "+
			"total physical lines must be ScrollbackLen()+rows=%d)", sbLen, got, sbLen+rows)
	}
	for y := 0; y < sbLen; y++ {
		want := emuOf(m).ScrollbackLine(y)
		got := fresh.Scrollback().Line(y)
		for x := 0; x < cols; x++ {
			assertCellEqual(t, x, y, lineCellAt(want, x), lineCellAt(got, x))
		}
	}
	if c := cellContent(lineCellAt(emuOf(m).ScrollbackLine(0), 0)); c != "h" {
		t.Fatalf("oldest scrollback line does not start with %q (history line 0): got %q", "h", c)
	}

	if want, got := emuOf(m).CursorPosition(), fresh.CursorPosition(); want != got {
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
	m := vtscreen.New(40, 6, 100)
	s := Func(VT)
	t.Cleanup(m.Close)
	m.Write([]byte("see " + wrapTestURL))

	assert.Contains(t, string(s.Serialize(m)), wrapTestURL)
}

func TestSerialize_ProgramHardBreakStaysBroken(t *testing.T) {
	m := vtscreen.New(40, 6, 100)
	s := Func(VT)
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
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte(setDECCKM))
	out := serialize(m)
	if !strings.Contains(out, setDECCKM) {
		t.Fatalf("re-attach redraw dropped DECCKM (?1h); arrows would emit CSI, breaking history: %q", out)
	}
}

func TestRegression_SerializeOmitsDECCKMWhenOff(t *testing.T) {
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte(setDECCKM))
	m.Write([]byte(resetDECCKM))
	out := serialize(m)
	if strings.Contains(out, setDECCKM) {
		t.Fatalf("re-attach redraw emitted ?1h despite a clean ?1l state: %q", out)
	}
}

func TestRegression_SerializeReassertsApplicationKeypad(t *testing.T) {
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte(deckpamSeq))
	if !shadowOf(m).KeypadApplication {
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
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte(deckpamSeq))
	m.Write([]byte("\x1b>"))
	if shadowOf(m).KeypadApplication {
		t.Fatal("ESC > did not clear keypadApplication shadow flag")
	}
	out := serialize(m)
	if strings.Contains(out, deckpamSeq) {
		t.Fatalf("re-attach redraw emitted ESC = despite numeric keypad: %q", out)
	}
}

func TestRegression_SerializeScrollRegionAndCursorBytes(t *testing.T) {
	m := vtscreen.New(80, 24, 100)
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
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte("\x1b[2;20r"))
	if !shadowOf(m).ScrollRegionSet {
		t.Fatal("test setup: DECSTBM was not tracked")
	}
	m.Resize(80, 30)
	if shadowOf(m).ScrollRegionSet {
		t.Fatal("Resize did not clear the stale shadow scroll region")
	}
	out := serialize(m)
	if strings.Contains(out, ansi.SetTopBottomMargins(2, 20)) {
		t.Fatalf("redraw re-emitted a stale DECSTBM after resize: %q", out)
	}
}

func TestRegression_SerializeStateResetAfterRIS(t *testing.T) {
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte("\x1b[2;20r"))
	m.Write([]byte("\x1b(0"))
	m.Write([]byte(deckpamSeq))
	m.Write([]byte("\x1bc"))

	risLeftover := shadowOf(m).ScrollRegionSet || shadowOf(m).KeypadApplication
	if risLeftover || shadowOf(m).G0 != 'B' {
		t.Fatalf("RIS did not clear un-surfaced shadow state: region=%v g0=%q keypad=%v",
			shadowOf(m).ScrollRegionSet, string(rune(shadowOf(m).G0)), shadowOf(m).KeypadApplication)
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
	m := vtscreen.New(80, 24, 100)
	m.Write([]byte("\x1bc\x1b="))
	if !shadowOf(m).KeypadApplication {
		t.Fatal("application keypad set after a same-chunk RIS was clobbered by applyRIS")
	}
	out := serialize(m)
	if !strings.Contains(out, deckpamSeq) {
		t.Fatalf("re-attach redraw dropped application keypad set after a same-chunk RIS: %q", out)
	}
}

func TestSerializeReconcilesAltDesyncSetsDegraded(t *testing.T) {
	m := vtscreen.New(20, 5, 100)
	s := Func(VT)

	shadowOf(m).AltScreen = true
	if degraded(m) {
		t.Fatal("model must not be degraded before the desync is observed")
	}

	_ = s.Serialize(m)

	if !degraded(m) {
		t.Fatal("alt-screen shadow desync must set Degraded()")
	}
	if shadowOf(m).AltScreen {
		t.Fatal("shadow.AltScreen must be reconciled to the emulator value (primary)")
	}

	_ = s.Serialize(m)
	if shadowOf(m).AltScreen {
		t.Fatal("reconciled shadow must stay consistent across serializes")
	}

	shadowOf(m).AltScreen = true
	_ = s.Serialize(m)
	if shadowOf(m).AltScreen {
		t.Fatal("second desync must also reconcile the shadow to the emulator")
	}
	if !degraded(m) {
		t.Fatal("Degraded() must remain sticky after a second desync")
	}
}

func TestRoundTripScrollbackWithTrailingBlankRows(t *testing.T) {
	const cols, rows = 20, 6
	m := vtscreen.New(cols, rows, 1000)
	s := Func(VT)

	var in []byte
	for i := 0; i < 14; i++ {
		in = append(in, []byte(fmt.Sprintf("history %d\r\n", i))...)
	}
	in = append(in, []byte("\x1b[2J\x1b[H")...)
	in = append(in, []byte("top one\r\ntop two")...)
	m.Write(in)

	if y := emuOf(m).CursorPosition().Y; y >= rows-1 {
		t.Fatalf("setup: cursor row %d is not above the bottom row %d", y, rows-1)
	}
	sbLen := emuOf(m).ScrollbackLen()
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

func wrapFlags(
	t *testing.T,
	m screen.Screen,
) string {
	t.Helper()
	emu := asVT(t, m).Emulator()
	var b strings.Builder
	b.WriteString("grid")
	for y := 0; y < emu.Height(); y++ {
		b.WriteString(" " + flagLetter(strconv.FormatBool(emu.RowWrapped(y))))
	}
	b.WriteString(" | scrollback")
	for i := 0; i < emu.ScrollbackLen(); i++ {
		b.WriteString(" " + flagLetter(strconv.FormatBool(emu.ScrollbackRowWrapped(i))))
	}
	return b.String()
}

func TestSerialize_RoundTripPreservesWrapFlags(t *testing.T) {
	const cols, rows = 20, 5
	url := "see " + wrapTestURL
	hardBreak := "see " + wrapTestURL[:16] + "\r\n" + wrapTestURL[16:]
	chain3 := strings.Repeat("0123456789", 5)
	spaceHead := "0123456789012345678 abc"
	blankCont := strings.Repeat("x", 20) + " "
	redCont := "1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7\r\n8\r\n9\x1b[H" + strings.Repeat("x", 20) + "\x1b[41mAB\x1b[m"
	fullCont := strings.Repeat("x", 20) + strings.Repeat("y", 20)
	wideCont := strings.Repeat("x", 20) + strings.Repeat("y", 18) + "日"
	earlyWide := strings.Repeat("x", 19) + "日y"
	tests := []struct {
		name, bytes string
		flags       string
		holds       string
	}{
		{name: "a soft-wrapped URL", bytes: url, flags: "grid F T T T F | scrollback"},
		{name: "an exact-fit hard break", bytes: hardBreak, flags: "grid F F T T F | scrollback"},
		{name: "a 3-row chain", bytes: chain3, flags: "grid F T T F F | scrollback"},
		{name: "a head in the scrollback, its tail on screen", bytes: url + "\r\n\r\n", flags: "grid T T T F F | scrollback F"},
		{name: "a head ending in a printed space", bytes: spaceHead + strings.Repeat("\r\n", 5), flags: "grid F F F F F | scrollback F T"},
		{name: "a blank continuation", bytes: blankCont + "\r\nnext", flags: "grid F T F F F | scrollback"},
		{name: "a styled URL", bytes: "\x1b[4;34m" + url + "\x1b[m", flags: "grid F T T T F | scrollback"},
		{name: "the alternate screen", bytes: "\x1b[?1049h" + url, flags: "grid F T T T F | scrollback"},
		{name: "a coloured continuation the client reaches by a scroll", bytes: redCont, flags: "grid F T F F F | scrollback F F F F"},
		{name: "a continuation that fills its row", bytes: fullCont + "\r\nz", flags: "grid F T F F F | scrollback"},
		{name: "a continuation ending in a wide glyph at the last column", bytes: wideCont + "\r\nz", flags: "grid F T F F F | scrollback"},
		{name: "a wide glyph wrapped early", bytes: earlyWide, flags: "grid F T F F F | scrollback", holds: "日"},
		{
			name: "a styled wide glyph wrapped early", bytes: "\x1b[41m" + earlyWide + "\x1b[m",
			flags: "grid F T F F F | scrollback", holds: "日",
		},
		{
			name: "a wide glyph wrapped early, in the scrollback", bytes: earlyWide + strings.Repeat("\r\n", 5),
			flags: "grid F F F F F | scrollback F T", holds: "日",
		},
		{
			name:  "chains deep in the scrollback",
			bytes: strings.Join([]string{url, hardBreak, chain3, blankCont, spaceHead, url}, "\r\n"),
			flags: "grid T F T T T | scrollback F T T T F F T T F T T F T F",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { assertRoundTripWrapFlags(t, cols, rows, tc.bytes, tc.flags, tc.holds) })
	}
}

func assertRoundTripWrapFlags(
	t *testing.T,
	cols int,
	rows int,
	bytes string,
	flags string,
	holds string,
) {
	t.Helper()
	m := vtscreen.New(cols, rows, 100)
	s := Func(VT)
	t.Cleanup(m.Close)
	m.Write([]byte(bytes))
	require.Equal(t, flags, wrapFlags(t, m), "test setup: the model's wrap bits")
	require.Contains(t, strings.Join(logicalLines(t, m), "\n"), holds, "test setup: the model's text")

	fresh := vtscreen.New(cols, rows, 100)
	t.Cleanup(fresh.Close)
	fresh.Write(s.Serialize(m))

	require.Equal(t, wrapFlags(t, m), wrapFlags(t, fresh), "wrap bits")
	require.Equal(t, gridString(m), gridString(fresh), "grid")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(fresh), "scrollback")
	assertSameCells(t, m, fresh)
}

func assertSameCells(
	t *testing.T,
	want screen.Screen,
	got screen.Screen,
) {
	t.Helper()
	w, g := asVT(t, want).Emulator(), asVT(t, got).Emulator()
	for y := 0; y < w.Height(); y++ {
		for x := 0; x < w.Width(); x++ {
			assertCellEqual(t, x, y, w.CellAt(x, y), g.CellAt(x, y))
		}
	}
	n := w.ScrollbackLen()
	for i := 0; i < n; i++ {
		for x := 0; x < w.Width(); x++ {
			assertCellEqual(t, x, i-n, lineCellAt(w.ScrollbackLine(i), x), lineCellAt(g.ScrollbackLine(i), x))
		}
	}
}

func plainText(cells []uv.Cell) string {
	var b strings.Builder
	for i := range cells {
		c := cells[i].Content
		if c == "" {
			c = " "
		}
		b.WriteString(c)
	}
	return b.String()
}

func scrollbackStrings(m screen.Screen) (out []string) {
	vm := observed(m)
	n := vm.Emulator().ScrollbackLen()
	out = make([]string, 0, n)
	for y := 0; y < n; y++ {
		scrolled := vm.Emulator().ScrollbackLine(y)
		cells := make([]uv.Cell, len(scrolled))
		copy(cells, scrolled)
		out = append(out, strings.TrimRight(plainText(cells), " "))
	}
	return out
}

func gridString(m screen.Screen) string {
	vm := observed(m)
	cols, rows := vm.Emulator().Width(), vm.Emulator().Height()
	var out strings.Builder
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			out.WriteString(cellText(vm.Emulator(), x, y))
		}
		out.WriteString("\n")
	}
	cur := vm.Emulator().CursorPosition()
	fmt.Fprintf(&out, "cursor=%d,%d alt=%v", cur.X, cur.Y, vm.Emulator().IsAltScreen())
	return out.String()
}

type segment struct {
	text    string
	wrapped bool
}

func logicalLines(
	t *testing.T,
	m screen.Screen,
) []string {
	t.Helper()
	emu := asVT(t, m).Emulator()
	var segments []segment
	for i := 0; i < emu.ScrollbackLen(); i++ {
		segments = append(segments, segment{text: padText(emu.ScrollbackLine(i), emu.Width()), wrapped: emu.ScrollbackRowWrapped(i)})
	}
	for y := 0; y < emu.Height(); y++ {
		segments = append(segments, segment{text: plainText(line.SnapshotRowInto(emu, nil, emu.Width(), y)), wrapped: emu.RowWrapped(y)})
	}
	return foldSegments(segments)
}

func foldSegments(
	segments []segment,
) (lines []string) {
	for _, seg := range segments {
		if seg.wrapped && len(lines) > 0 {
			lines[len(lines)-1] += seg.text
			continue
		}
		lines = append(lines, seg.text)
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return lines
}

func padText(
	cells []uv.Cell,
	cols int,
) string {
	return plainText(line.PadToCols(cells, cols))
}

func flagLetter(
	flag string,
) string {
	return strings.ToUpper(flag[:1])
}

func cellText(
	emu emulator.Emulator,
	x int,
	y int,
) string {
	cell := emu.CellAt(x, y)
	if cell == nil {
		return " "
	}
	return cell.String()
}

const wrapTestURL = "https://example.com/docs/guide/getting-started?ref=crowbar"

func asVT(
	t *testing.T,
	m screen.Screen,
) capability.Observed {
	t.Helper()
	o, ok := m.Input.(capability.Observed)
	require.True(t, ok, "%T is not the x/vt model", m.Input)
	return o
}
