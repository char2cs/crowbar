package model

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"
	"testing"
	"unsafe"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
	"github.com/stretchr/testify/assert"
)

func TestEmulatorDrainsDeviceQueryReplies(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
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
) emulator {
	return emulatorOf(&fakeEmu{cols: cols, rows: rows, panicByte: 0xff})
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
	live, ok := m.emu.cellGrid.(*fakeEmu)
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
	m := newVTModel(80, 24, 100, newVTEmu)

	m.Write([]byte("\x1b]0;both\x07"))
	if m.shadow.title != "both" || m.shadow.iconName != "both" {
		t.Fatalf("OSC 0 title/icon = %q/%q", m.shadow.title, m.shadow.iconName)
	}
	m.Write([]byte("\x1b]2;mytitle\x07"))
	if m.Title() != "mytitle" {
		t.Fatalf("title = %q", m.Title())
	}
	m.Write([]byte("\x1b]1;myicon\x07"))
	if m.shadow.iconName != "myicon" {
		t.Fatalf("icon = %q", m.shadow.iconName)
	}

	m.Write([]byte("\x1b[?1049h"))
	if !m.shadow.altScreen {
		t.Fatal("alt screen flag not set")
	}
	m.Write([]byte("\x1b[?25l"))
	if m.shadow.cursorVisible {
		t.Fatal("cursor visibility not cleared")
	}
	m.Write([]byte("\x1b[4 q"))
	if !m.shadow.cursorShapeSet || m.shadow.cursorShape != vt.CursorUnderline {
		t.Fatalf("cursor style = %v set=%v", m.shadow.cursorShape, m.shadow.cursorShapeSet)
	}

	m.Write([]byte("\x1b[?1000h"))
	if !m.shadow.modes[1000] {
		t.Fatal("mode 1000 not enabled")
	}
	m.Write([]byte("\x1b[?1000l"))
	if m.shadow.modes[1000] {
		t.Fatal("mode 1000 not disabled")
	}

	m.Write([]byte("\x1b]10;rgb:ff/00/00\x07"))
	m.Write([]byte("\x1b]11;rgb:00/ff/00\x07"))
	m.Write([]byte("\x1b]12;rgb:00/00/ff\x07"))
	if !allColorsSet(m) {
		t.Fatalf("color set flags = %v %v %v", m.shadow.fgSet, m.shadow.bgSet, m.shadow.cursorColorSet)
	}
}

func allColorsSet(m *vtModel) bool {
	return m.shadow.fgSet && m.shadow.bgSet && m.shadow.cursorColorSet
}

func anyColorSet(m *vtModel) bool {
	return m.shadow.fgSet || m.shadow.bgSet || m.shadow.cursorColorSet
}

func transientStateLeft(m *vtModel) bool {
	screenState := m.shadow.altScreen || m.shadow.modes[decModeMouseNormal]
	return screenState || m.shadow.cursorShapeSet || m.shadow.scrollRegionSet
}

func TestObserveModeIgnoresANSIModes(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Write([]byte("\x1b[4h"))
	if len(m.shadow.modes) != 0 {
		t.Fatalf("ANSI mode leaked into shadow modes: %v", m.shadow.modes)
	}
}

func TestObserveDefaultColorNilClearsFlag(t *testing.T) {
	m := newVTModel(80, 24, 100, newVTEmu)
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
	m := newVTModel(80, 24, 100, newVTEmu)
	m.Resize(100, 40)
	if m.Cols() != 100 || m.Rows() != 40 {
		t.Fatalf("resize size = %dx%d", m.Cols(), m.Rows())
	}

	m.shadow.altScreen = true
	m.shadow.modes[1000] = true
	m.shadow.modes[7] = false
	m.shadow.cursorShapeSet = true
	m.shadow.scrollRegionSet = true
	m.OnForegroundReset()
	if transientStateLeft(m) {
		t.Fatal("OnForegroundReset did not clear transient state")
	}
	if _, ok := m.shadow.modes[7]; ok {
		t.Fatal("OnForegroundReset did not restore autowrap default")
	}

	m.shadow.title = "x"
	m.Close()
	if m.shadow.title != "" || m.shadow.g0 != 'B' {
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
	m := newVTModel(20, 5, 100, newVTEmu)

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
	if m.shadow.altScreen {
		t.Fatal("shadow.altScreen still set after OnForegroundReset")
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
	if m.emu.IsAltScreen() || m.shadow.altScreen {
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
	m := newVTModel(20, 5, 100, newVTEmu)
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
	payload := string(serializeVT(terminalModelOf(m)))
	if strings.Contains(payload, ansi.SetMode(ansi.DECMode(1049))) {
		t.Fatalf("serialized payload re-asserts ?1049h into idle prompt:\n%q", payload)
	}
}

func TestResponseSink_ReceivesCPRAnswer(t *testing.T) {
	m, _ := New(20, 5, 100)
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
	m := newVTModel(20, 5, 100, newVTEmu)
	m.Write([]byte("\x1b[?2004h"))
	payload := serializeVT(terminalModelOf(m))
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

func (rb resizeBench) model(b *testing.B) (
	TerminalModel,
	Serializer,
) {
	b.Helper()
	m, ser := New(rb.from[0], rb.from[1], 10000)
	b.Cleanup(m.Close)
	m.Write([]byte(rb.output))
	return m, ser
}

func BenchmarkResize(b *testing.B) {
	for _, rb := range resizeBenches() {
		b.Run(rb.name, rb.benchmarkResize)
	}
}

func (rb resizeBench) benchmarkResize(b *testing.B) {
	m, _ := rb.model(b)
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

func BenchmarkSerialize(b *testing.B) {
	for _, rb := range resizeBenches() {
		b.Run(rb.name, rb.benchmarkSerialize)
	}
}

func (rb resizeBench) benchmarkSerialize(b *testing.B) {
	m, ser := rb.model(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = ser.Serialize(m)
	}
}

func TestModelBytesAccountsGridAndScrollback(t *testing.T) {
	m, _ := New(80, 24, 1000)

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
