package vtscreen

import (
	"bytes"
	"cmp"
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

func TestEmulatorDrainsDeviceQueryReplies(t *testing.T) {
	m := newVTModel(80, 24, 100, emulator.NewVT)
	done := make(chan struct{})
	go func() {
		m.Write([]byte("\x1b[c\x1b[6n\x1b]10;?\x1b\\"))
		close(done)
	}()
	<-done
	if m.Degraded() {
		t.Fatal("draining a device query must not degrade the model")
	}
	m.Close()
}

type fakeEmu struct {
	cols       int
	rows       int
	panicByte  byte
	written    []byte
	scrollback []uv.Line
	closed     int
}

func (f *fakeEmu) Write(p []byte) {
	if bytes.IndexByte(p, f.panicByte) >= 0 {
		var corrupted []int
		_ = corrupted[len(p)]
	}
	f.written = append(f.written, p...)
}

func (f *fakeEmu) Resize(
	cols int,
	rows int,
) {
	f.cols, f.rows = cols, rows
}
func (f *fakeEmu) Width() int  { return f.cols }
func (f *fakeEmu) Height() int { return f.rows }
func (f *fakeEmu) CellAt(
	x int,
	y int,
) *uv.Cell {
	return nil
}
func (f *fakeEmu) CursorPosition() uv.Position { return uv.Pos(0, 0) }
func (f *fakeEmu) IsAltScreen() bool           { return false }
func (f *fakeEmu) ScrollbackLen() int          { return len(f.scrollback) }
func (f *fakeEmu) ScrollbackLine(y int) uv.Line {
	if y < 0 || y >= len(f.scrollback) {
		return nil
	}
	return f.scrollback[y]
}
func (f *fakeEmu) RowWrapped(int) bool                   { return false }
func (f *fakeEmu) ScrollbackRowWrapped(int) bool         { return false }
func (f *fakeEmu) Close()                                { f.closed++ }
func (f *fakeEmu) SetResponseSink(func(p []byte))        {}
func (f *fakeEmu) SetDefaultBackgroundColor(color.Color) {}
func (f *fakeEmu) SetDefaultForegroundColor(color.Color) {}

func panickingEmulator(
	cols int,
	rows int,
	_ vt.Callbacks,
	_ int,
) emulator.Emulator {
	return emulator.Of(&fakeEmu{cols: cols, rows: rows, panicByte: 0xff})
}

func TestWriteRecoversParsePanicAndRecreates(t *testing.T) {
	m := newVTModel(80, 24, 100, panickingEmulator)
	m.Write([]byte("clean"))
	if m.Degraded() {
		t.Fatal("model degraded before any panic")
	}
	if m.ParsePanics() != 0 {
		t.Fatalf("ParsePanics = %d before panic", m.ParsePanics())
	}

	m.Write([]byte{0xff})
	if !m.Degraded() {
		t.Fatal("model not degraded after recovered panic")
	}
	if m.ParsePanics() != 1 {
		t.Fatalf("ParsePanics = %d, want 1", m.ParsePanics())
	}
	if m.Cols() != 80 || m.Rows() != 24 {
		t.Fatalf("size after recreate = %dx%d, want 80x24", m.Cols(), m.Rows())
	}
}

func TestWriteRecoverDiscardsScrollbackContent(t *testing.T) {
	m := newVTModel(80, 24, 100, panickingEmulator)
	live, ok := m.emu.Cells.(*fakeEmu)
	if !ok {
		t.Fatal("setup: model does not run on the fake emulator")
	}
	live.scrollback = []uv.Line{{{Content: "h"}}, {{Content: "i"}}}
	if m.emu.ScrollbackLen() != 2 {
		t.Fatalf("setup: scrollback len = %d, want 2", m.emu.ScrollbackLen())
	}

	m.Write([]byte{0xff})

	if !m.Degraded() {
		t.Fatal("model not degraded after recovered panic")
	}
	if got := m.emu.ScrollbackLen(); got != 0 {
		t.Fatalf("scrollback content survived recreate (len=%d); the doc/UPSTREAM "+
			"accepted-residual claim that history is lost on recreate is now false — "+
			"update both if history is intentionally preserved", got)
	}
}

func TestCallbacksFeedShadowState(t *testing.T) {
	m := newVTModel(80, 24, 100, emulator.NewVT)

	m.Write([]byte("\x1b]0;both\x07"))
	if m.shadow.Title != "both" || m.shadow.IconName != "both" {
		t.Fatalf("OSC 0 title/icon = %q/%q", m.shadow.Title, m.shadow.IconName)
	}
	m.Write([]byte("\x1b]2;mytitle\x07"))
	if m.Title() != "mytitle" {
		t.Fatalf("title = %q", m.Title())
	}
	m.Write([]byte("\x1b]1;myicon\x07"))
	if m.shadow.IconName != "myicon" {
		t.Fatalf("icon = %q", m.shadow.IconName)
	}

	m.Write([]byte("\x1b[?1049h"))
	if !m.shadow.AltScreen {
		t.Fatal("alt screen flag not set")
	}
	m.Write([]byte("\x1b[?25l"))
	if m.shadow.CursorVisible {
		t.Fatal("cursor visibility not cleared")
	}
	m.Write([]byte("\x1b[4 q"))
	if !m.shadow.CursorShapeSet || m.shadow.CursorShape != vt.CursorUnderline {
		t.Fatalf("cursor style = %v set=%v", m.shadow.CursorShape, m.shadow.CursorShapeSet)
	}

	m.Write([]byte("\x1b[?1000h"))
	if !m.shadow.Modes[1000] {
		t.Fatal("mode 1000 not enabled")
	}
	m.Write([]byte("\x1b[?1000l"))
	if m.shadow.Modes[1000] {
		t.Fatal("mode 1000 not disabled")
	}

	m.Write([]byte("\x1b]10;rgb:ff/00/00\x07"))
	m.Write([]byte("\x1b]11;rgb:00/ff/00\x07"))
	m.Write([]byte("\x1b]12;rgb:00/00/ff\x07"))
	if !allColorsSet(m) {
		t.Fatalf("color set flags = %v %v %v", m.shadow.FgSet, m.shadow.BgSet, m.shadow.CursorColorSet)
	}
}

func allColorsSet(m *vtModel) bool {
	return m.shadow.FgSet && m.shadow.BgSet && m.shadow.CursorColorSet
}

func anyColorSet(m *vtModel) bool {
	return m.shadow.FgSet || m.shadow.BgSet || m.shadow.CursorColorSet
}

func transientStateLeft(m *vtModel) bool {
	screenState := m.shadow.AltScreen || m.shadow.Modes[decmode.DecModeMouseNormal]
	return screenState || m.shadow.CursorShapeSet || m.shadow.ScrollRegionSet
}

func TestObserveModeIgnoresANSIModes(t *testing.T) {
	m := newVTModel(80, 24, 100, emulator.NewVT)
	m.Write([]byte("\x1b[4h"))
	if len(m.shadow.Modes) != 0 {
		t.Fatalf("ANSI mode leaked into shadow modes: %v", m.shadow.Modes)
	}
}

func TestObserveDefaultColorNilClearsFlag(t *testing.T) {
	m := newVTModel(80, 24, 100, emulator.NewVT)
	m.observeDefaultColor(0, color.RGBA{R: 1})
	m.observeDefaultColor(1, color.RGBA{G: 1})
	m.observeDefaultColor(2, color.RGBA{B: 1})
	if !allColorsSet(m) {
		t.Fatal("color set flags not set")
	}
	m.observeDefaultColor(0, nil)
	m.observeDefaultColor(1, nil)
	m.observeDefaultColor(2, nil)
	if anyColorSet(m) {
		t.Fatal("color set flags not cleared by nil")
	}
}

func TestResizeAndForegroundResetAndClose(t *testing.T) {
	m := newVTModel(80, 24, 100, emulator.NewVT)
	m.Resize(100, 40)
	if m.Cols() != 100 || m.Rows() != 40 {
		t.Fatalf("resize size = %dx%d", m.Cols(), m.Rows())
	}

	m.shadow.AltScreen = true
	m.shadow.Modes[1000] = true
	m.shadow.Modes[7] = false
	m.shadow.CursorShapeSet = true
	m.shadow.ScrollRegionSet = true
	m.OnForegroundReset()
	if transientStateLeft(m) {
		t.Fatal("OnForegroundReset did not clear transient state")
	}
	if _, ok := m.shadow.Modes[7]; ok {
		t.Fatal("OnForegroundReset did not restore autowrap default")
	}

	m.shadow.Title = "x"
	m.Close()
	if m.shadow.Title != "" || m.shadow.G0 != 'B' {
		t.Fatal("Close did not reset shadow state")
	}
}

func contentOrSpace(
	c *uv.Cell,
) string {
	if c == nil || c.Content == "" {
		return " "
	}
	return c.Content
}

func gridSnapshot(m *vtModel) string {
	var b strings.Builder
	cols, rows := m.emu.Width(), m.emu.Height()
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			b.WriteString(contentOrSpace(m.emu.CellAt(x, y)))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestOnForegroundReset_PreservesScreen(t *testing.T) {
	if strings.Contains(foregroundResetTeardown, "\x1bc") {
		t.Fatal("teardown contains RIS (ESC c); it must preserve grid + scrollback")
	}

	cases := []struct {
		name  string
		enter string
	}{
		{"DECSET1049", "\x1b[?1049h"},
		{"DECSET47", "\x1b[?47h"},
		{"DECSET1047", "\x1b[?1047h"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertResetPreservesScreen(t, tc.enter) })
	}
}

func assertResetPreservesScreen(
	t *testing.T,
	enter string,
) {
	t.Helper()
	m := newVTModel(20, 5, 100, emulator.NewVT)

	m.Write([]byte("\x1b]2;myshell\x07"))
	m.Write([]byte("alpha\r\nbravo\r\ncharlie"))
	m.Write([]byte("\x1b[2;4H"))

	wantGrid := gridSnapshot(m)
	wantCursor := m.emu.CursorPosition()
	wantTitle := m.Title()
	wantScrollback := m.emu.ScrollbackLen()

	m.Write([]byte(enter))

	m.OnForegroundReset()

	if m.emu.IsAltScreen() {
		t.Fatal("emu still in alt buffer after OnForegroundReset; serializer would " +
			"re-emit ?1049h + the stale alt grid into the idle prompt")
	}
	if m.shadow.AltScreen {
		t.Fatal("shadow.AltScreen still set after OnForegroundReset")
	}
	if got := gridSnapshot(m); got != wantGrid {
		t.Fatalf("primary grid mutated by reset:\n got %q\nwant %q", got, wantGrid)
	}
	if got := m.emu.CursorPosition(); got != wantCursor {
		t.Fatalf("cursor moved by reset: got %v want %v", got, wantCursor)
	}
	if got := m.Title(); got != wantTitle {
		t.Fatalf("title changed by reset: got %q want %q", got, wantTitle)
	}
	if got := m.emu.ScrollbackLen(); got != wantScrollback {
		t.Fatalf("scrollback length changed by reset: got %d want %d", got, wantScrollback)
	}

	m.OnForegroundReset()
	if m.emu.IsAltScreen() || m.shadow.AltScreen {
		t.Fatal("second OnForegroundReset re-entered alt buffer")
	}
	if got := gridSnapshot(m); got != wantGrid {
		t.Fatalf("second reset mutated grid:\n got %q\nwant %q", got, wantGrid)
	}
	if got := m.emu.CursorPosition(); got != wantCursor {
		t.Fatalf("second reset moved cursor: got %v want %v", got, wantCursor)
	}
}

func TestOnForegroundReset_DrivesEmuOutOfAltScreen(t *testing.T) {
	m := newVTModel(20, 5, 100, emulator.NewVT)
	m.Write([]byte("idle$ "))
	m.Write([]byte("\x1b[?1049h"))
	m.Write([]byte("ALT-APP-CONTENT"))
	if !m.emu.IsAltScreen() {
		t.Fatal("setup: ?1049h did not put emu in alt buffer")
	}

	m.OnForegroundReset()

	if m.emu.IsAltScreen() {
		t.Fatal("emu still in alt buffer after OnForegroundReset")
	}
	payload := string(serialize.VT(screenOf(m)))
	if strings.Contains(payload, ansi.SetMode(ansi.DECMode(1049))) {
		t.Fatalf("serialized payload re-asserts ?1049h into idle prompt:\n%q", payload)
	}
}

func TestResponseSink_ReceivesCPRAnswer(t *testing.T) {
	m := New(20, 5, 100)
	t.Cleanup(func() { m.Close() })
	got := make(chan []byte, 4)
	m.SetResponseSink(func(p []byte) {
		cp := append([]byte(nil), p...)
		got <- cp
	})
	m.Write([]byte("\x1b[6n"))

	reply := <-got
	assert.Regexp(t, `\x1b\[\d+;\d+R`, string(reply), "CPR reply expected")
}

func TestModeReassertedThroughSerializerRoundTrip(t *testing.T) {
	m := newVTModel(20, 5, 100, emulator.NewVT)
	m.Write([]byte("\x1b[?2004h"))
	payload := serialize.VT(screenOf(m))
	if !strings.Contains(string(payload), ansi.SetMode(ansi.DECMode(2004))) {
		t.Fatal("bracketed-paste mode not re-asserted in payload")
	}
}

type resizeBench struct {
	name     string
	from, to [2]int
	output   string
}

func resizeBenches() []resizeBench {
	short := strings.Repeat(strings.Repeat("s", 40)+"\r\n", 10000)
	return []resizeBench{
		{name: "short-lines-10k", from: [2]int{120, 40}, to: [2]int{90, 40}, output: short},
		{name: "one-chain-10k", from: [2]int{200, 40}, to: [2]int{80, 40}, output: strings.Repeat("c", 200*10000) + "\r\n"},
		{name: "height-only", from: [2]int{120, 40}, to: [2]int{120, 30}, output: short},
	}
}

func (rb resizeBench) model(b *testing.B) screen.Screen {
	b.Helper()
	m := New(rb.from[0], rb.from[1], 10000)
	b.Cleanup(m.Close)
	m.Write([]byte(rb.output))
	return m
}

func BenchmarkResize(b *testing.B) {
	for _, rb := range resizeBenches() {
		b.Run(rb.name, rb.benchmarkResize)
	}
}

func (rb resizeBench) benchmarkResize(b *testing.B) {
	m := rb.model(b)
	sizes := [][2]int{rb.to, rb.from}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		size := sizes[i%len(sizes)]
		m.Resize(size[0], size[1])
	}
	b.ReportMetric(float64(m.ModelBytes()), "modelB")
	b.ReportMetric(float64(m.ModelBytes()/bytesPerCell)*float64(unsafe.Sizeof(uv.Cell{})), "cellB")
}

func TestModelBytesAccountsGridAndScrollback(t *testing.T) {
	m := New(80, 24, 1000)

	base := m.ModelBytes()
	if want := int64(80 * 24 * bytesPerCell); base != want {
		t.Fatalf("empty model bytes = %d, want %d", base, want)
	}

	var in []byte
	for i := 0; i < 30; i++ {
		in = append(in, []byte(fmt.Sprintf("line %d\r\n", i))...)
	}
	m.Write(in)

	if grown := m.ModelBytes(); grown <= base {
		t.Fatalf("model bytes must grow with scrollback: base=%d grown=%d", base, grown)
	}
}

func TestRowWrapped(t *testing.T) {
	const (
		wrap   = "0123456789ABCDEFGHIJ"
		thirty = "0123456789ABCDEFGHIJKLMNOPQRST"
		parked = "hist\r\n\r\n\r\n\r\n\x1b[Htop"
	)
	crlf := func(n int) string { return strings.Repeat("\r\n", n) }
	tests := []struct {
		name       string
		bytes      string
		resize     [2]int
		after      string
		maxLines   int
		grid       string
		scrollback string
		screen     string
		history    string
	}{
		{name: "autowrap sets it", bytes: wrap, grid: "F T F F"},
		{name: "exact fit + CRLF is a hard break", bytes: "0123456789\r\nABCDEFGHIJ", grid: "F F F F"},
		{name: "autowrap off", bytes: "\x1b[?7l" + wrap, grid: "F F F F"},
		{name: "EL0 at col 0 clears", bytes: wrap + "\x1b[2;1H\x1b[K", grid: "F F F F"},
		{name: "EL0 mid-row keeps", bytes: wrap + "\x1b[2;5H\x1b[K", grid: "F T F F"},
		{name: "ED2 clears", bytes: wrap + "\x1b[2J", grid: "F F F F"},
		{
			name:  "flag travels with its row; orphan keeps it when scrollback holds the head",
			bytes: wrap + "\r\n\r\n\r\nX", grid: "T F F F", scrollback: "F",
		},
		{name: "scrollback carries flags", bytes: thirty + crlf(4), grid: "F F F F", scrollback: "F T T"},
		{name: "alt screen never keeps an orphan row 0", bytes: "\x1b[?1049h" + wrap + crlf(4), grid: "F F F F"},
		{name: "alt screen drops the flag of a row scrolled to the top", bytes: "\x1b[?1049h" + wrap + crlf(3), grid: "F F F F"},
		{
			name:  "a wider screen rejoins a chain",
			bytes: thirty + crlf(3), resize: [2]int{15, 4}, grid: "T F F F", scrollback: "F", history: "0123456789ABCDE",
		},
		{
			name:  "a narrower screen rewraps a chain",
			bytes: thirty + crlf(3), resize: [2]int{6, 4},
			grid: "T F F F", scrollback: "F T T T", history: "012345|6789AB|CDEFGH|IJKLMN",
		},
		{
			name:  "a taller screen pulls history down",
			bytes: thirty + crlf(3), resize: [2]int{10, 5}, grid: "T T F F F", scrollback: "F", history: "0123456789",
		},
		{name: "a wide glyph past the last column wraps early", bytes: "012345678日x", grid: "F T F F", screen: "012345678\n日x\n\n"},
		{name: "a wide glyph ending at the last column leaves a pending wrap", bytes: "01234567日x", grid: "F T F F", screen: "01234567日\nx\n\n"},
		{name: "EL1 at the last column keeps", bytes: wrap + "\x1b[2;10H\x1b[1K", grid: "F T F F"},
		{name: "ECH with n >= cols keeps", bytes: wrap + "\x1b[2;1H\x1b[10X", grid: "F T F F"},
		{
			name:  "ring eviction clears the new oldest line",
			bytes: thirty + crlf(5), maxLines: 3, grid: "F F F F", scrollback: "F T F",
		},
		{name: "ED0 at col 0 clears the cursor row and below", bytes: thirty + "\x1b[2;1H\x1b[J", grid: "F F F F"},
		{name: "ED0 mid-row keeps the cursor row, clears below", bytes: thirty + "\x1b[2;5H\x1b[J", grid: "F T F F"},
		{name: "ED1 clears the cursor row and above", bytes: thirty + "\x1b[2;5H\x1b[1J", grid: "F F T F"},
		{name: "ED1 at the last column clears the row below", bytes: thirty + "\x1b[2;10H\x1b[1J", grid: "F F F F"},
		{name: "ED2 saves rows with their flags", bytes: wrap + "\x1b[2J", grid: "F F F F", scrollback: "F T"},
		{
			name:  "ED2 drops the flag of a row whose blank head is not saved",
			bytes: "X" + crlf(4) + "\x1b[H" + wrap + "\x1b[1;1H\x1b[2K\x1b[2J", grid: "F F F F", scrollback: "F F",
		},
		{name: "LF onto a wrapped row clears it", bytes: wrap + "\x1b[1;1H\n", grid: "F F F F"},
		{name: "IND onto a wrapped row keeps it", bytes: wrap + "\x1b[1;1H\x1bD", grid: "F T F F"},
		{name: "IL moves flags down with their rows", bytes: wrap + "\x1b[2;1H\x1b[L", grid: "F F T F"},
		{name: "DL moves flags up with their rows", bytes: thirty + "\x1b[2;1H\x1b[M", grid: "F T F F"},
		{name: "a scroll adds an unwrapped bottom row", bytes: thirty + "UVWXYZabcd\r\n", grid: "T T T F", scrollback: "F"},
		{
			name:  "autowrap on the bottom row scrolls its head into the scrollback",
			bytes: thirty + "UVWXYZabcdefghijklmn", grid: "T T T T", scrollback: "F",
		},
		{
			name:  "a margin-confined scroll saves its top row without the head left on screen",
			bytes: "X" + crlf(4) + "\x1b[2;4r" + wrap + "\x1b[S", grid: "F F F F", scrollback: "F F",
		},
		{name: "RI moves flags down with their rows", bytes: wrap + "\x1b[H\x1bM", grid: "F F T F"},
		{name: "RIS clears", bytes: wrap + "\x1bc", grid: "F F F F"},
		{name: "a 1-row alt screen never flags row 0", bytes: "\x1b[?1049h", resize: [2]int{10, 1}, after: wrap, grid: "F"},
		{
			name:  "a scroll under a top margin drops row 0's flag",
			bytes: thirty + crlf(3) + "\x1b[2;4r\x1b[S", grid: "F F F F", scrollback: "F T F",
		},
		{
			name:  "alt exit after a shrink, then ED0",
			bytes: parked + "\x1b[4;1Hprompt\x1b[?1049h", resize: [2]int{10, 2}, after: "\x1b[?1049l\x1b[J",
			grid: "F F", screen: "\nprompt", history: "hist|top|",
		},
		{
			name:  "DECSC, a shrink, DECRC, then EL2",
			bytes: parked + "\x1b[4;1H\x1b7", resize: [2]int{10, 2}, after: "\x1b8\x1b[2K",
			grid: "F F", screen: "\n", history: "hist|top|",
		},
		{
			name:  "DECSC, a shrink, DECRC, then EL0 at col 0",
			bytes: parked + "\x1b[4;1H\x1b7", resize: [2]int{10, 2}, after: "\x1b8\x1b[K",
			grid: "F F", screen: "\n", history: "hist|top|",
		},
		{
			name:  "a bottom margin past the screen is clamped: DL at its top",
			bytes: parked + "\x1b[1;20r\x1b[M",
			grid:  "F F F F", screen: "\n\n\n", history: "hist|top",
		},
		{
			name:  "a bottom margin past the screen is clamped: LF scrolls at the last row",
			bytes: parked + "\x1b[1;20r\x1b[20B\n",
			grid:  "F F F F", screen: "\n\n\n", history: "hist|top",
		},
		{
			name:  "a shrink resets the margins",
			bytes: parked + "\x1b[1;4r", resize: [2]int{10, 2}, after: "\x1b[M",
			grid: "F F", screen: "\n", history: "hist|top",
		},
		{
			name:  "a right margin past the screen is clamped: a wrap scrolls into the scrollback",
			bytes: "\x1b[?69h\x1b[1;20s" + thirty + crlf(4),
			grid:  "F F F F", scrollback: "F T T", history: "0123456789|ABCDEFGHIJ|KLMNOPQRST",
		},
		{
			name:  "ED3 drops the scrollback flags with their lines",
			bytes: thirty + crlf(4) + "\x1b[3J" + crlf(2), grid: "F F F F", scrollback: "F F",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vm := newVTModel(10, 4, cmp.Or(tc.maxLines, 100), emulator.NewVT)
			t.Cleanup(vm.Close)
			vm.Write([]byte(tc.bytes))
			resizeUnlessZero(vm, tc.resize)
			vm.Write([]byte(tc.after))
			assert.False(t, vm.Degraded(), "the emulator must not panic")
			assertGridFlags(t, vm, tc.grid)
			assertScrollbackFlags(t, vm, tc.scrollback)
			assertScreenWhenSet(t, vm, tc.screen)
			assertHistoryWhenSet(t, vm, tc.history)
		})
	}
}

func resizeUnlessZero(
	vm *vtModel,
	size [2]int,
) {
	if size == [2]int{} {
		return
	}
	vm.Resize(size[0], size[1])
}

func assertGridFlags(
	t *testing.T,
	vm *vtModel,
	want string,
) {
	t.Helper()
	grid := make([]string, vm.emu.Height())
	for y := range grid {
		grid[y] = flagLetter(strconv.FormatBool(vm.emu.RowWrapped(y)))
	}
	assert.Equal(t, want, strings.Join(grid, " "), "grid flags")
	assert.False(t, vm.emu.RowWrapped(-1), "a row above the grid reads unwrapped")
	assert.False(t, vm.emu.RowWrapped(vm.emu.Height()), "a row below the grid reads unwrapped")
}

func assertScrollbackFlags(
	t *testing.T,
	vm *vtModel,
	want string,
) {
	t.Helper()
	if want == "" {
		return
	}
	sb := make([]string, vm.emu.ScrollbackLen())
	for i := range sb {
		sb[i] = flagLetter(strconv.FormatBool(vm.emu.ScrollbackRowWrapped(i)))
	}
	assert.Equal(t, want, strings.Join(sb, " "), "scrollback flags")
}

func assertScreenWhenSet(
	t *testing.T,
	vm *vtModel,
	want string,
) {
	t.Helper()
	if want == "" {
		return
	}
	assert.Equal(t, want, vm.ScreenText(), "screen")
}

func assertHistoryWhenSet(
	t *testing.T,
	vm *vtModel,
	want string,
) {
	t.Helper()
	if want == "" {
		return
	}
	assert.Equal(t, want, strings.Join(scrollbackStrings(vm), "|"), "scrollback text")
}

func TestResizeReflow(t *testing.T) {
	const (
		thirty = "0123456789ABCDEFGHIJKLMNOPQRST"
		t36    = thirty + "UVWXYZ\r\nhello\r\n"
		tall   = "x"
		main   = "0123456789ABCDEFGHIJ\r\n\x1b[?1049h\x1b[H0123456789ABCDEFGHIJ"
	)
	tallChain := strings.Repeat(tall, 60) + "\r\ny"
	tests := []struct {
		name     string
		bytes    string
		size     [2]int
		maxLines int
		resizes  [][2]int
		after    string
		flags    string
		history  string
		screen   string
		cursor   string
	}{
		{
			name: "a shrink rewraps every chain but the cursor's", bytes: t36, resizes: [][2]int{{6, 4}},
			flags: "grid T T F F | scrollback F T T T", history: "012345|6789AB|CDEFGH|IJKLMN",
			screen: "OPQRST\nUVWXYZ\nhello\n", cursor: "0,3",
		},
		{
			name: "a grow rejoins them", bytes: t36, resizes: [][2]int{{15, 4}},
			flags: "grid T T F F | scrollback F", history: "0123456789ABCDE",
			screen: "FGHIJKLMNOPQRST\nUVWXYZ\nhello\n", cursor: "0,3",
		},
		{
			name: "toggling back restores the model", bytes: t36, resizes: [][2]int{{6, 4}, {15, 4}, {10, 4}},
			flags: "grid T T F F | scrollback F T", history: "0123456789|ABCDEFGHIJ",
			screen: "KLMNOPQRST\nUVWXYZ\nhello\n", cursor: "0,3",
		},
		{
			name: "the cursor's chain is only truncated", bytes: thirty, resizes: [][2]int{{6, 4}},
			flags: "grid F T T F | scrollback", screen: "012345\nABCDEF\nKLMNOP\n", cursor: "5,2",
		},
		{
			name: "the cursor's chain is not rejoined on a grow", bytes: thirty[:24], resizes: [][2]int{{15, 4}},
			flags: "grid F T T F | scrollback", screen: "0123456789\nABCDEFGHIJ\nKLMN\n", cursor: "4,2",
		},
		{
			name: "wide glyphs crossing the new edge move whole on a shrink", bytes: "01234日本語\r\nx", resizes: [][2]int{{6, 4}},
			flags: "grid F T F F | scrollback", screen: "01234\n日本語\nx\n", cursor: "1,2",
		},
		{
			name: "a wide glyph at the new edge moves whole on a grow", bytes: "abcde日f\r\nx", size: [2]int{4, 4},
			resizes: [][2]int{{6, 4}}, flags: "grid F T F F | scrollback", screen: "abcde\n日f\nx\n", cursor: "1,2",
		},
		{
			name: "a blank continuation vanishes on a grow", bytes: "0123456789A\b\x1b[X\r\nx", resizes: [][2]int{{15, 4}},
			flags: "grid F F F F | scrollback", screen: "0123456789\nx\n\n", cursor: "1,1",
		},
		{
			name: "a chain taller than the viewport rewraps through the scrollback", bytes: tallChain, resizes: [][2]int{{6, 4}},
			flags:   "grid T T T F | scrollback F T T T T T T",
			history: strings.Repeat("xxxxxx|", 6) + "xxxxxx", screen: "xxxxxx\nxxxxxx\nxxxxxx\ny", cursor: "1,3",
		},
		{
			name: "a chain taller than the viewport rejoins on a grow", bytes: tallChain, resizes: [][2]int{{15, 4}},
			flags: "grid T T T F | scrollback F", history: strings.Repeat(tall, 15),
			screen: strings.Repeat(strings.Repeat(tall, 15)+"\n", 3) + "y", cursor: "1,3",
		},
		{
			name: "the cap drops the oldest rows a shrink adds", bytes: thirty + "\r\n\r\n\r\n", maxLines: 3,
			resizes: [][2]int{{6, 4}}, flags: "grid T F F F | scrollback F T T", history: "6789AB|CDEFGH|IJKLMN",
			screen: "OPQRST\n\n\n", cursor: "0,3",
		},
		{
			name: "the alternate screen is truncated, never reflowed", bytes: main, resizes: [][2]int{{6, 4}},
			flags: "grid F T F F | scrollback F", history: "012345", screen: "012345\nABCDEF\n\n", cursor: "5,1",
		},
		{
			name: "a later row a wide glyph shortens drops its stale cell", bytes: "0123456789a日cdefgh\r\nz", size: [2]int{10, 6},
			resizes: [][2]int{{6, 6}}, flags: "grid F T T T F F | scrollback", screen: "012345\n6789a\n日cdef\ngh\nz\n", cursor: "1,4",
		},
		{
			name: "the cursor's chain blanks a wide glyph the new edge splits", bytes: "01234日", resizes: [][2]int{{6, 4}},
			flags: "grid F F F F | scrollback", screen: "01234\n\n\n", cursor: "5,0",
		},
		{
			name: "the alternate screen's top row loses its flag with no history", bytes: "\x1b[?1049h\x1b[2H" + thirty,
			resizes: [][2]int{{10, 2}}, flags: "grid F T | scrollback", screen: "ABCDEFGHIJ\nKLMNOPQRST", cursor: "9,1",
		},
		{
			name: "the primary screen under it is reflowed", bytes: main, resizes: [][2]int{{6, 4}}, after: "\x1b[?1049l",
			flags: "grid T T T F | scrollback F", history: "012345", screen: "6789AB\nCDEFGH\nIJ\n", cursor: "0,3",
		},
		{
			name: "DECSC below a chain restores to its line", bytes: thirty + "\r\n\x1b7", resizes: [][2]int{{6, 4}},
			after: "\x1b8X", flags: "grid T T T F | scrollback F T", history: "012345|6789AB",
			screen: "CDEFGH\nIJKLMN\nOPQRST\nX", cursor: "1,3",
		},
		{
			name: "DECSC below a chain moves up by the rows a grow removes", bytes: thirty + "\r\n\x1b7",
			resizes: [][2]int{{15, 4}}, after: "\x1b8X", flags: "grid F T F F | scrollback",
			screen: "0123456789ABCDE\nFGHIJKLMNOPQRST\nX\n", cursor: "1,2",
		},
		{
			name: "DECSC above a chain moves by the rows it adds", bytes: "\x1b7\r\n" + thirty + "\r\n", resizes: [][2]int{{6, 4}},
			after: "\x1b8X", flags: "grid T T T F | scrollback F F T", history: "|012345|6789AB",
			screen: "XDEFGH\nIJKLMN\nOPQRST\n", cursor: "1,0",
		},
		{
			name: "a chain below the cursor pops the rows it adds", bytes: "\x1b[3;1Habcdefghijklmnopqrst\x1b[H",
			resizes: [][2]int{{4, 4}}, flags: "grid F T T T | scrollback", screen: "\nijkl\nmnop\nqrst", cursor: "0,3",
		},
		{
			name: "a pending wrap resumes past the old edge on a grow", bytes: "0123456789", resizes: [][2]int{{15, 4}},
			after: "X", flags: "grid F F F F | scrollback", screen: "0123456789X\n\n\n", cursor: "11,0",
		},
		{
			name: "a pending wrap ends on a shrink", bytes: "0123456789", resizes: [][2]int{{6, 4}},
			after: "X", flags: "grid F F F F | scrollback", screen: "01234X\n\n\n",
		},
		{
			name: "a height-only resize reflows nothing", bytes: t36, resizes: [][2]int{{10, 3}},
			flags: "grid T F F | scrollback F T T", history: "0123456789|ABCDEFGHIJ|KLMNOPQRST",
			screen: "UVWXYZ\nhello\n", cursor: "0,2",
		},
		{
			name: "a same-size resize changes nothing", bytes: t36, resizes: [][2]int{{10, 4}},
			flags: "grid T T F F | scrollback F T", history: "0123456789|ABCDEFGHIJ",
			screen: "KLMNOPQRST\nUVWXYZ\nhello\n", cursor: "0,3",
		},
		{
			name: "a 1-column resize truncates and never reflows", bytes: "0123456789ABCDEFGHIJ\r\nx",
			resizes: [][2]int{{1, 4}, {10, 4}}, flags: "grid F T F F | scrollback", screen: "0\nA\nx\n", cursor: "0,2",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			size := cmp.Or(tc.size, [2]int{10, 4})
			vm := newVTModel(size[0], size[1], cmp.Or(tc.maxLines, 100), emulator.NewVT)
			t.Cleanup(vm.Close)
			vm.Write([]byte(tc.bytes))
			resizeEach(t, vm, tc.resizes)
			vm.Write([]byte(tc.after))
			require.False(t, vm.Degraded(), "the emulator must not panic")
			assert.Equal(t, tc.flags, wrapFlags(t, vm), "wrap flags")
			assert.Equal(t, tc.history, strings.Join(scrollbackStrings(vm), "|"), "scrollback text")
			assert.Equal(t, tc.screen, vm.ScreenText(), "screen")
			assertCursorWhenSet(t, vm, tc.cursor)
		})
	}
}

func resizeEach(
	t *testing.T,
	vm *vtModel,
	sizes [][2]int,
) {
	t.Helper()
	for _, r := range sizes {
		vm.Resize(r[0], r[1])
		assertScrollbackFits(t, vm, r)
	}
}

func assertScrollbackFits(
	t *testing.T,
	vm *vtModel,
	size [2]int,
) {
	t.Helper()
	for i := range vm.emu.ScrollbackLen() {
		require.LessOrEqual(t, len(vm.emu.ScrollbackLine(i)), size[0], "scrollback line %d after %v", i, size)
	}
}

func assertCursorWhenSet(
	t *testing.T,
	vm *vtModel,
	want string,
) {
	t.Helper()
	if want == "" {
		return
	}
	pos := vm.emu.CursorPosition()
	assert.Equal(t, want, fmt.Sprintf("%d,%d", pos.X, pos.Y), "cursor")
}

func TestResize_AllocsDoNotGrowWithHistory(t *testing.T) {
	allocs := func(history int) int {
		vm := newVTModel(120, 40, 10000, emulator.NewVT)
		t.Cleanup(vm.Close)
		vm.Write([]byte(strings.Repeat(strings.Repeat("s", 40)+"\r\n", history)))
		widths := []int{90, 120}
		toggles := 0
		return int(testing.AllocsPerRun(20, func() {
			vm.Resize(widths[toggles%len(widths)], 40)
			toggles++
		}))
	}
	small, large := allocs(100), allocs(10000)
	require.Equal(t, small, large, "allocations per 120<->90 toggle at 100 and 10,000 history lines")
	t.Logf("allocations per resize: %d at 100 history lines, %d at 10,000", small, large)
}

func flagLetter(
	flag string,
) string {
	return strings.ToUpper(flag[:1])
}

func wrapFlags(
	t *testing.T,
	vm *vtModel,
) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("grid")
	for y := 0; y < vm.emu.Height(); y++ {
		b.WriteString(" " + flagLetter(strconv.FormatBool(vm.emu.RowWrapped(y))))
	}
	b.WriteString(" | scrollback")
	for i := 0; i < vm.emu.ScrollbackLen(); i++ {
		b.WriteString(" " + flagLetter(strconv.FormatBool(vm.emu.ScrollbackRowWrapped(i))))
	}
	return b.String()
}

func scrollbackStrings(
	vm *vtModel,
) (out []string) {
	n := vm.emu.ScrollbackLen()
	out = make([]string, 0, n)
	for y := 0; y < n; y++ {
		cells := make([]uv.Cell, len(vm.emu.ScrollbackLine(y)))
		copy(cells, vm.emu.ScrollbackLine(y))
		out = append(out, strings.TrimRight(cellsText(cells), " "))
	}
	return out
}

func cellsText(
	cells []uv.Cell,
) string {
	var text strings.Builder
	for i := range cells {
		text.WriteString(cmp.Or(cells[i].Content, " "))
	}
	return text.String()
}
