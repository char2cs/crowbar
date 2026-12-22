package diff

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/vtscreen"
)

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

func vtOf(
	m screen.Screen,
) capability.Observed {
	o, _ := m.Input.(capability.Observed)
	return o
}

func degraded(
	m screen.Screen,
) bool {
	health, ok := m.Input.(capability.Health)
	return ok && health.Degraded()
}

func flagLetter(
	flag string,
) string {
	return strings.ToUpper(flag[:1])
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

func asVT(
	t *testing.T,
	m screen.Screen,
) capability.Observed {
	t.Helper()
	o, ok := m.Input.(capability.Observed)
	require.True(t, ok, "%T is not the x/vt model", m.Input)
	return o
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

type foreignInput struct{}

func (foreignInput) Write([]byte) {}

func (foreignInput) Resize(
	int,
	int,
) {
}

func (foreignInput) OnForegroundReset() {}

func lineCellAt(
	l uv.Line,
	x int,
) *uv.Cell {
	if x < 0 || x >= len(l) {
		return nil
	}
	return &l[x]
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

func scrollbackStrings(m screen.Screen) (out []string) {
	vm := vtOf(m)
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

func newTestModel(
	t *testing.T,
	cols int,
	rows int,
) (
	screen.Screen,
	serialize.Encoder,
) {
	t.Helper()
	m := vtscreen.New(cols, rows, 200)
	s := serialize.Func(serialize.VT)
	t.Cleanup(func() { m.Close() })
	return m, s
}

func TestEmitter_ForeignModelNeedsKeyframe(t *testing.T) {
	e := New()
	foreign := screen.Screen{Input: foreignInput{}}
	e.Prime(foreign)
	data, needKeyframe := e.Emit(foreign)
	require.True(t, needKeyframe, "a foreign model can never be diffed")
	require.Nil(t, data)
}

func TestEmitter_UnprimedNeedsKeyframe(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	e := New()
	data, needKeyframe := e.Emit(m)
	assert.True(t, needKeyframe, "an unprimed emitter must demand a keyframe")
	assert.Nil(t, data)
}

func TestEmitter_NoChangeEmitsNothing(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	m.Write([]byte("hello"))
	e := New()
	e.Prime(m)
	data, needKeyframe := e.Emit(m)
	assert.False(t, needKeyframe)
	assert.Empty(t, data, "no model change → no bytes")
}

func TestEmitter_DirtyLineRewritten(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	m.Write([]byte("hello"))
	e := New()
	e.Prime(m)

	m.Write([]byte("X"))
	data, needKeyframe := e.Emit(m)
	require.False(t, needKeyframe)
	s := string(data)
	assert.Contains(t, s, "\x1b[1;1H", "dirty row must be addressed absolutely")
	assert.Contains(t, s, "helloX")
	assert.NotContains(t, s, "\x1b[2;1H")
}

func TestEmitter_ResizeNeedsKeyframe(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	e := New()
	e.Prime(m)
	m.Resize(30, 5)
	_, needKeyframe := e.Emit(m)
	assert.True(t, needKeyframe, "dimension change must invalidate the diff base")
}

func TestEmitter_InvalidateForcesKeyframe(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	e := New()
	e.Prime(m)
	e.Invalidate()
	_, needKeyframe := e.Emit(m)
	assert.True(t, needKeyframe)
}

func TestEmitter_AltScreenFlipNeedsKeyframe(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b[?1049h"))
	_, needKeyframe := e.Emit(m)
	assert.True(t, needKeyframe, "alt-screen flip must invalidate the diff base")
}

func TestEmitter_PrimeAfterKeyframeResumesDiffing(t *testing.T) {
	m, _ := newTestModel(t, 20, 5)
	e := New()
	e.Prime(m)
	m.Resize(30, 5)
	_, need := e.Emit(m)
	require.True(t, need)
	e.Prime(m)
	data, need := e.Emit(m)
	assert.False(t, need)
	assert.Empty(t, data)
}

func TestEmitter_ScrollRegionChangeNeedsKeyframe(t *testing.T) {
	m, _ := newTestModel(t, 10, 5)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b[2;5r"))
	_, need := e.Emit(m)
	assert.True(t, need, "a new scroll region invalidates the absolute-CUP diff base")
}

func TestEmitter_OriginModeChangeNeedsKeyframe(t *testing.T) {
	m, _ := newTestModel(t, 10, 5)
	e := New()
	e.Prime(m)
	m.Write([]byte("\x1b[?6h"))
	_, need := e.Emit(m)
	assert.True(t, need, "origin mode invalidates the absolute-CUP diff base")
}

func BenchmarkDiffEcho(b *testing.B) {
	m := vtscreen.New(170, 50, 1000)
	defer m.Close()
	e := New()
	e.Prime(m)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Write([]byte("x"))
		_, _ = e.Emit(m)
	}
}

func BenchmarkDiffFullRepaint(b *testing.B) {
	m := vtscreen.New(170, 50, 1000)
	defer m.Close()
	e := New()
	e.Prime(m)
	frameA := buildFullScreen('A', 170, 50)
	frameB := buildFullScreen('B', 170, 50)
	b.ResetTimer()
	frames := [][]byte{frameA, frameB}
	for i := 0; i < b.N; i++ {
		m.Write(frames[i%len(frames)])
		_, _ = e.Emit(m)
	}
}

func BenchmarkDiffScrollBurst(b *testing.B) {
	m := vtscreen.New(170, 50, 10000)
	defer m.Close()
	e := New()
	e.Prime(m)
	var burst []byte
	for i := 0; i < 100; i++ {
		burst = append(burst, []byte(fmt.Sprintf("line %04d with some payload text\r\n", i))...)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Write(burst)
		_, _ = e.Emit(m)
	}
}

func buildFullScreen(
	ch byte,
	cols int,
	rows int,
) []byte {
	out := []byte("\x1b[1;1H")
	fill := make([]byte, cols)
	for i := range fill {
		fill[i] = ch
	}
	for y := 0; y < rows; y++ {
		out = append(out, []byte(fmt.Sprintf("\x1b[%d;1H", y+1))...)
		out = append(out, fill...)
	}
	return out
}

type clientSim struct {
	t          *testing.T
	cols, rows int
	sb         int
	m          screen.Screen
}

func newClientSim(
	t *testing.T,
	cols int,
	rows int,
	sb int,
) (c *clientSim) {
	t.Helper()
	c = &clientSim{t: t, cols: cols, rows: rows, sb: sb}
	c.reset()
	return c
}

func (c *clientSim) reset() {
	if c.m.Input != nil {
		c.m.Close()
	}
	m := vtscreen.New(c.cols, c.rows, c.sb)
	c.m = m
}

func (c *clientSim) resize(
	cols int,
	rows int,
) {
	c.cols, c.rows = cols, rows
}

func (c *clientSim) redraw(
	data []byte,
) {
	c.reset()
	c.m.Write(data)
}

func (c *clientSim) patch(
	data []byte,
) {
	if len(data) == 0 {
		return
	}
	c.m.Write(data)
}

func gridString(m screen.Screen) string {
	vm := vtOf(m)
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

func conformanceStep(
	t *testing.T,
	m screen.Screen,
	e Emitter,
	ser serialize.Encoder,
	sim *clientSim,
	chunk []byte,
) (needKeyframe bool) {
	t.Helper()
	m.Write(chunk)
	data, needKeyframe := e.Emit(m)
	if needKeyframe {
		sim.redraw(ser.Serialize(m))
		e.Prime(m)
	}
	sim.patch(data)
	require.Equal(t, gridString(m), gridString(sim.m),
		"client grid diverged from model after chunk %q", string(chunk))
	want, got := wrapFlags(t, m), wrapFlags(t, sim.m)
	if asVT(t, m).Emulator().IsAltScreen() {
		grid, _, _ := strings.Cut(want, " | ")
		want = grid + " | scrollback"
	}
	require.Equal(t, want, got, "client wrap flags diverged from model after chunk %q", string(chunk))
	return needKeyframe
}

func TestConformance_ScriptedScenarios(t *testing.T) {
	scenarios := [][]string{
		{"hello", " world", "\r\nline2", "\x1b[2Jcleared", "\x1b[1;1Htop"},
		{"a\r\nb\r\nc\r\nd\r\ne\r\nf\r\ng"},
		{"\x1b[?1049h", "TUI FRAME", "\x1b[2;3Hmid", "\x1b[?1049l"},
		{"\x1b[31mred\x1b[0m plain", "\x1b[1;44mbold-on-blue\x1b[m"},
		{"\x1b]0;title-a\x07out", "\x1b[?2004h", "paste-mode-on"},
		{"tab\thandling", "\rcarriage", "\x1b[5Dback"},
		{
			"\x1b[2;4r",
			"\x1b[2;1Hr1\r\nr2\r\nr3\r\nr4\r\nr5",
			"\x1b[r",
			"after-clear",
		},
		{
			"\x1b[?6h",
			"\x1b[2;3Hox",
			"\x1b[?6l",
			"\x1b[1;1Hend",
		},
		{
			"\x1b]0;first-title\x07",
			"\x1b[?2004h",
			"\x1b]0;second-title\x07",
			"\x1b[?25l",
			"\x1b[?2004l",
			"\x1b]0;third-title\x07",
			"\x1b[?25h",
		},
		{"see " + wrapTestURL[:20], wrapTestURL[20:]},
		{"0123456789012345678 abc", "\x1b[2;2HZ", "\x1b[1;1HZ"},
		{strings.Repeat("x", 20) + "\r\nyyy", "\x1b[1;1H" + strings.Repeat("x", 20) + "yyy"},
		{strings.Repeat("x", 25), "\x1b[2;1H\x1b[2Kxxxxx"},
		{strings.Repeat("0123456789", 5), "\x1b[2;5HZ"},
		{strings.Repeat("x", 25), "\x1b[?7l", "\x1b[2;1Habc", "\x1b[?7h\x1b[2;1Hdef"},
		{"\r\n\r\n\r\n" + strings.Repeat("x", 25) + "\x1b[1;4r", "\x1b[4;3HZ", "\x1b[5;3HZ"},
	}
	for i, chunks := range scenarios {
		t.Run(fmt.Sprintf("scenario-%d", i), func(t *testing.T) { runScriptedScenario(t, chunks) })
	}
}

func runScriptedScenario(
	t *testing.T,
	chunks []string,
) {
	t.Helper()
	m, ser := newTestModel(t, 20, 6)
	sim := newClientSim(t, 20, 6, 200)
	t.Cleanup(func() { sim.m.Close() })
	e := New()
	for _, chunk := range chunks {
		conformanceStep(t, m, e, ser, sim, []byte(chunk))
	}
}

func resizeStep(
	t *testing.T,
	m screen.Screen,
	e Emitter,
	ser serialize.Encoder,
	sim *clientSim,
	cols int,
	rows int,
) {
	t.Helper()
	m.Resize(cols, rows)
	sim.resize(cols, rows)
	_, needKeyframe := e.Emit(m)
	require.True(t, needKeyframe, "a resize to %dx%d demands a keyframe", cols, rows)
	sim.redraw(ser.Serialize(m))
	e.Prime(m)
	assertSound(t, m, "after the resize")
	require.Equal(t, gridString(m), gridString(sim.m), "grid at %dx%d", cols, rows)
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m), "scrollback at %dx%d", cols, rows)
	require.Equal(t, wrapFlags(t, m), wrapFlags(t, sim.m), "wrap bits at %dx%d", cols, rows)
	assertSameCells(t, m, sim.m)
}

func assertSound(
	t *testing.T,
	m screen.Screen,
	where string,
) {
	t.Helper()
	vm := asVT(t, m)
	require.False(t, degraded(m), "the model degraded: %s", where)
	for i := 0; i < vm.Emulator().ScrollbackLen(); i++ {
		require.LessOrEqual(t, len(vm.Emulator().ScrollbackLine(i)), vm.Emulator().Width(), "scrollback line %d: %s", i, where)
	}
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

func resizeChains() string {
	return "see " + wrapTestURL + "\r\nab\r\n" + strings.Repeat("a", 45) + "\r\nshort\r\n" +
		strings.Repeat("b", 30) + "\r\n"
}

func TestConformance_ResizeKeyframeRebuildsReflowedChains(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)
	conformanceStep(t, m, e, ser, sim, []byte("\r\n"+resizeChains()+resizeChains()))
	_, history, _ := strings.Cut(wrapFlags(t, m), "| ")
	require.Contains(t, history, "T", "test setup: a chain in the scrollback")

	for _, size := range [][2]int{{13, 6}, {20, 6}, {33, 6}, {20, 6}, {20, 4}, {20, 9}, {20, 6}} {
		resizeStep(t, m, e, ser, sim, size[0], size[1])
		require.False(t, conformanceStep(t, m, e, ser, sim, []byte(strings.Repeat("c", 25)+"\r\n")),
			"output after the %v keyframe takes the diff path", size)
	}
}

func TestConformance_WidthToggleRestoresTheModel(t *testing.T) {
	bytes := []byte(strings.Repeat("line\r\n", 8) + resizeChains() + resizeChains())
	for _, cols := range []int{13, 7, 33} {
		ref, _ := newTestModel(t, 20, 6)
		ref.Write(bytes)
		m, _ := newTestModel(t, 20, 6)
		m.Write(bytes)

		m.Resize(cols, 6)
		m.Resize(20, 6)
		assertSound(t, m, "after the toggle")
		require.Equal(t, gridString(ref), gridString(m), "grid after 20 -> %d -> 20", cols)
		require.Equal(t, scrollbackStrings(ref), scrollbackStrings(m), "scrollback after 20 -> %d -> 20", cols)
		require.Equal(t, wrapFlags(t, ref), wrapFlags(t, m), "wrap bits after 20 -> %d -> 20", cols)
		assertSameCells(t, ref, m)
	}
}

func TestConformance_TallChainSurvivesResize(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)
	chain := strings.Repeat("x", 400)
	conformanceStep(t, m, e, ser, sim, []byte("\r\n"+chain+"\r\n"))

	for _, cols := range []int{7, 33, 20} {
		resizeStep(t, m, e, ser, sim, cols, 6)
		require.Contains(t, logicalLines(t, sim.m), chain, "the client holds the chain whole at %d columns", cols)
	}
}

func TestConformance_WideGlyphAtTheEdgeAcrossResize(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)
	wide := strings.Repeat("ab日", 12) + "\r\n" + strings.Repeat("x", 19) + "日本語\r\n" +
		strings.Repeat("y", 18) + "日z\r\n" + strings.Repeat("語", 15) + "\r\n"
	conformanceStep(t, m, e, ser, sim, []byte("\r\n"+wide+wide))

	for _, cols := range []int{13, 20, 7, 33, 19, 20} {
		resizeStep(t, m, e, ser, sim, cols, 6)
	}
}

func TestConformance_AltScreenIsNotReflowed(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)
	conformanceStep(t, m, e, ser, sim, []byte("\r\n"+resizeChains()))
	conformanceStep(t, m, e, ser, sim, []byte("\x1b[?1049h\x1b[H0123456789ABCDEFGHIJKLMNO\r\nplain"))
	require.Equal(t, "grid F T F F F F", strings.SplitN(wrapFlags(t, m), " |", 2)[0], "test setup")

	m.Resize(12, 6)
	sim.resize(12, 6)
	_, needKeyframe := e.Emit(m)
	require.True(t, needKeyframe)
	sim.redraw(ser.Serialize(m))
	e.Prime(m)
	require.Equal(t, "0123456789AB\nKLMNO\nplain\n\n\n", screenText(m), "the alt grid is truncated")
	require.Equal(t, "grid F T F F F F", strings.SplitN(wrapFlags(t, m), " |", 2)[0], "and keeps its flags")
	require.Equal(t, gridString(m), gridString(sim.m))

	require.True(t, conformanceStep(t, m, e, ser, sim, []byte("\x1b[?1049l")), "leaving the alt screen")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m))
	require.Equal(t, wrapFlags(t, m), wrapFlags(t, sim.m))
	require.Contains(t, logicalLines(t, m), "see "+wrapTestURL, "the primary screen underneath was reflowed whole")
	assertSameCells(t, m, sim.m)
}

func TestConformance_RandomizedResizeWalk(t *testing.T) {
	steps, wrappedChecks := 0, 0
	for seed := int64(1); seed <= 400; seed++ {
		n, w := walkSeed(t, seed, resizingMode())
		steps, wrappedChecks = steps+n, wrappedChecks+w
	}
	require.NotZero(t, wrappedChecks, "test setup: the walk compares wrap bits while lines wrap")
	t.Logf("%d steps, %d wrap-bit comparisons with a wrapped line", steps, wrappedChecks)
}

const xtermResizeFixturePath = "testdata/xterm-resize-reflow.json"

type xtermResizeScenario struct {
	Name        string `json:"name"`
	Cols        int    `json:"cols"`
	Rows        int    `json:"rows"`
	Scrollback  int    `json:"scrollback"`
	ToCols      int    `json:"toCols"`
	ToRows      int    `json:"toRows"`
	Raw         string `json:"raw"`
	Before      string `json:"before"`
	After       string `json:"after"`
	Saturated   bool   `json:"saturated"`
	PendingWrap bool   `json:"pendingWrap"`
}

func TestConformance_XtermResizeFixture(t *testing.T) {
	var history strings.Builder
	for i := 0; i < 30; i++ {
		history.WriteString(strings.Repeat(string(rune('a'+i%26)), 45) + "\r\n")
	}
	alt := resizeChains() + "\x1b[?1049h\x1b[H" + strings.Repeat("A", 25) + "\r\nalt"
	wide := strings.Repeat("ab日", 10) + "\r\n" + strings.Repeat("x", 19) + "日本語\r\n"
	scenarios := []xtermResizeScenario{
		{Name: "shrink", ToCols: 13, ToRows: 6, Raw: resizeChains()},
		{Name: "grow", ToCols: 33, ToRows: 6, Raw: resizeChains()},
		{Name: "chainInHistoryShrink", ToCols: 13, ToRows: 6, Raw: resizeChains() + strings.Repeat("\r\n", 6)},
		{Name: "chainInHistoryGrow", ToCols: 33, ToRows: 6, Raw: resizeChains() + strings.Repeat("\r\n", 6)},
		{Name: "wideAtTheEdge", ToCols: 13, ToRows: 6, Raw: wide + wide},
		{Name: "wideShortensALaterRow", ToCols: 13, ToRows: 6, Raw: strings.Repeat("w", 25) + "日" + strings.Repeat("v", 10) + "\r\nz"},
		{Name: "cursorChain", ToCols: 13, ToRows: 6, Raw: "short\r\n" + strings.Repeat("z", 45)},
		{Name: "heightShrink", ToCols: 20, ToRows: 4, Raw: resizeChains()},
		{Name: "heightGrow", ToCols: 20, ToRows: 9, Raw: resizeChains() + strings.Repeat("\r\n", 6)},
		{Name: "altScreen", ToCols: 13, ToRows: 6, Raw: alt},
		{Name: "saturated", ToCols: 13, ToRows: 6, Raw: history.String(), Saturated: true},
		{Name: "pendingWrap", ToCols: 33, ToRows: 6, Raw: "\r\n" + strings.Repeat("p", 20), PendingWrap: true},
		{Name: "printedSpacesKnownDivergence", ToCols: 10, ToRows: 6, Raw: strings.Repeat("x", 20) + "   \r\nnext"},
	}
	for i := range scenarios {
		sc := &scenarios[i]
		sc.Cols, sc.Rows, sc.Scrollback = 20, 6, 50
		m := vtscreen.New(sc.Cols, sc.Rows, sc.Scrollback)
		ser := serialize.Func(serialize.VT)
		m.Write([]byte(sc.Raw))
		sc.Before = string(ser.Serialize(m))
		m.Resize(sc.ToCols, sc.ToRows)
		sc.After = string(ser.Serialize(m))
		m.Close()
	}
	encoded, err := json.MarshalIndent(struct {
		Scenarios []xtermResizeScenario `json:"scenarios"`
	}{scenarios}, "", "  ")
	require.NoError(t, err)
	encoded = append(encoded, '\n')
	if os.Getenv(updateXtermFixtureEnv) != "" {
		require.NoError(t, os.WriteFile(xtermResizeFixturePath, encoded, 0o600))
	}
	want, err := os.ReadFile(xtermResizeFixturePath)
	require.NoError(t, err)
	require.Equal(t, string(want), string(encoded), "the resize changed: rerun with -update, then the web resize tests")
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

func screenText(
	m screen.Screen,
) string {
	reader, _ := m.Input.(capability.ScreenReader)
	return reader.ScreenText()
}

func backing(s []uv.Cell) uintptr {
	if cap(s) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&s[:1][0]))
}

func allocTestEmu(
	t *testing.T,
) emulator.Emulator {
	t.Helper()
	m, _ := newTestModel(t, 10, 3)
	m.Write([]byte("hello"))
	return vtOf(m).Emulator()
}

func TestSnapshotRowInto_ReusesBackingArray(t *testing.T) {
	emu := allocTestEmu(t)

	first := line.SnapshotRowInto(emu, nil, 10, 0)
	addr := backing(first)
	if addr == 0 {
		t.Fatal("first snapshot allocated nothing")
	}

	second := line.SnapshotRowInto(emu, first, 10, 0)
	if backing(second) != addr {
		t.Error("snapshotRowInto reallocated instead of reusing a large-enough dst")
	}
	if len(second) != 10 {
		t.Errorf("len = %d, want 10", len(second))
	}
}

func TestSnapshotRowInto_ReusesTruncatedRow(t *testing.T) {
	emu := allocTestEmu(t)

	row := line.SnapshotRowInto(emu, nil, 10, 0)
	addr := backing(row)

	refilled := line.SnapshotRowInto(emu, row[:0], 10, 0)
	if backing(refilled) != addr {
		t.Error("a truncated row was not reused — the scroll path will allocate every row, every emit")
	}
	if len(refilled) != 10 {
		t.Fatalf("len = %d, want 10", len(refilled))
	}
	fresh := line.SnapshotRowInto(emu, nil, 10, 0)
	for x := range fresh {
		if !fresh[x].Equal(&refilled[x]) {
			t.Fatalf("reused row differs from a fresh snapshot at x=%d", x)
		}
	}
}

func TestRowEqualsGrid_TruncatedRowForcesRewrite(t *testing.T) {
	emu := allocTestEmu(t)

	row := line.SnapshotRowInto(emu, nil, 10, 0)
	if !rowEqualsGrid(emu, row, 10, 0) {
		t.Fatal("a fresh snapshot should compare equal to its own row")
	}
	if rowEqualsGrid(emu, row[:0], 10, 0) {
		t.Error("a truncated row must NOT compare equal — it is the forced-rewrite marker")
	}
	if rowEqualsGrid(emu, nil, 10, 0) {
		t.Error("a nil row must NOT compare equal")
	}
}

func TestSnapshotRowInto_GrowsWhenDstTooSmall(t *testing.T) {
	emu := allocTestEmu(t)

	got := line.SnapshotRowInto(emu, make([]uv.Cell, 0, 4), 10, 0)
	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}
	fresh := line.SnapshotRowInto(emu, nil, 10, 0)
	for x := range fresh {
		if !fresh[x].Equal(&got[x]) {
			t.Fatalf("grown row differs from a fresh snapshot at x=%d", x)
		}
	}
}
