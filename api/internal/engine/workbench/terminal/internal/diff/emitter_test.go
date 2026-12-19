package diff

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/render"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/trait"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
) trait.Observed {
	o, _ := m.Input.(trait.Observed)
	return o
}

func degraded(
	m screen.Screen,
) bool {
	health, ok := m.Input.(trait.Health)
	return ok && health.Degraded()
}

func flagLetter(
	wrapped bool,
) string {
	if wrapped {
		return "T"
	}
	return "F"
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
		b.WriteString(" " + flagLetter(emu.RowWrapped(y)))
	}
	b.WriteString(" | scrollback")
	for i := 0; i < emu.ScrollbackLen(); i++ {
		b.WriteString(" " + flagLetter(emu.ScrollbackRowWrapped(i)))
	}
	return b.String()
}

func asVT(
	t *testing.T,
	m screen.Screen,
) trait.Observed {
	t.Helper()
	o, ok := m.Input.(trait.Observed)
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
		line := vm.Emulator().ScrollbackLine(y)
		cells := make([]uv.Cell, len(line))
		copy(cells, line)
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
	render.Serializer,
) {
	t.Helper()
	m := model.New(cols, rows, 200)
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

func TestEmitter_ScrollbackDeltaEmittedBeforeScreenDiff(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)

	m.Write([]byte("one\r\ntwo\r\nthree\r\nfour\r\nfive"))
	data, need := e.Emit(m)
	require.False(t, need)
	s := string(data)

	assert.Contains(t, s, "one")
	assert.Contains(t, s, "two")
	sbIdx := strings.Index(s, "one")
	screenIdx := strings.LastIndex(s, "\x1b[1;1H")
	require.GreaterOrEqual(t, screenIdx, 0)
	assert.Less(t, sbIdx, screenIdx, "scrollback delta must precede the final screen-diff repaint")
}

func TestEmitter_NoScrollbackDeltaWhenNoneCommitted(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	m.Write([]byte("hi"))
	e := New()
	e.Prime(m)
	m.Write([]byte("!"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Equal(t, 1, strings.Count(string(data), "\x1b[1;1H"))
}

func TestEmitter_ClientScrollbackReceivesCommittedContent(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	sim, _ := newTestModel(t, 10, 3)
	e := New()
	e.Prime(m)

	m.Write([]byte("one\r\ntwo\r\nthree\r\nfour\r\nfive"))
	data, need := e.Emit(m)
	require.False(t, need)
	sim.Write(data)

	vmAuth := vtOf(m)
	simSB := scrollbackStrings(sim)
	require.Len(t, simSB, vmAuth.Emulator().ScrollbackLen(), "sim must gain exactly the committed line count")
	for y := 0; y < vmAuth.Emulator().ScrollbackLen(); y++ {
		authLine := vmAuth.Emulator().ScrollbackLine(y)
		authCells := make([]uv.Cell, len(authLine))
		copy(authCells, authLine)
		authText := strings.TrimRight(plainText(authCells), " ")
		assert.Equal(t, authText, simSB[y], "scrollback line %d", y)
	}
}

func TestEmitter_AltScreenSkipsScrollback(t *testing.T) {
	m, _ := newTestModel(t, 10, 3)
	e := New()
	m.Write([]byte("\x1b[?1049h"))
	_, need := e.Emit(m)
	require.True(t, need)
	e.Prime(m)
	m.Write([]byte("APP"))
	data, need := e.Emit(m)
	require.False(t, need)
	assert.Contains(t, string(data), "APP")
}

func TestEmitter_RotationAnchorLostForcesKeyframe(t *testing.T) {
	const capLines = 300
	m := model.New(20, 5, capLines)
	t.Cleanup(func() { m.Close() })
	e := New()

	var fill []byte
	for i := 0; i < capLines+50; i++ {
		fill = append(fill, fmt.Sprintf("pre-%04d\r\n", i)...)
	}
	m.Write(fill)
	require.Equal(t, capLines, vtOf(m).Emulator().ScrollbackLen(), "test setup: ring must be saturated")
	e.Prime(m)

	var gap []byte
	for i := 0; i < rotationScanLimit+50; i++ {
		gap = append(gap, fmt.Sprintf("post-%04d\r\n", i)...)
	}
	m.Write(gap)

	_, need := e.Emit(m)
	assert.True(t, need,
		"an anchor evicted past rotationScanLimit must force a keyframe resync, not a misanchored diff")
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

func TestEmitter_SoftWrappedURLWrittenUnbroken(t *testing.T) {
	m := model.New(40, 6, 100)
	t.Cleanup(m.Close)
	e := New()
	e.Prime(m)

	m.Write([]byte("see " + wrapTestURL))
	data, needKeyframe := e.Emit(m)
	require.False(t, needKeyframe)
	assert.Contains(t, string(data), wrapTestURL)
}

func TestEmitter_ProgramHardBreakNotJoined(t *testing.T) {
	m := model.New(40, 6, 100)
	t.Cleanup(m.Close)
	e := New()
	e.Prime(m)

	m.Write([]byte("see " + wrapTestURL[:36] + "\r\n" + wrapTestURL[36:]))
	data, needKeyframe := e.Emit(m)
	require.False(t, needKeyframe)
	frame := string(data)
	assert.Contains(t, frame, wrapTestURL[:36])
	assert.Contains(t, frame, wrapTestURL[36:])
	assert.NotContains(t, frame, wrapTestURL)
}

func TestEmitter_ChainWrittenAsOneFlow(t *testing.T) {
	m, _ := newTestModel(t, 20, 6)
	m.Write([]byte(strings.Repeat("x", 25)))
	e := New()
	e.Prime(m)
	x20 := strings.Repeat("x", 20)

	frames := []struct {
		name, chunk, want string
	}{
		{name: "an edited head", chunk: "\x1b[1;1Hab", want: "\x1b[1;1H\x1b[Kab" + x20[2:] + "xxxxx\x1b[K\x1b[1;3H"},
		{name: "an edited tail", chunk: "\x1b[2;1Hcd", want: "\x1b[2;1Hcdxxx\x1b[K\x1b[2;3H"},
		{name: "autowrap turned off", chunk: "\x1b[?7l", want: "\x1b[?7l"},
		{
			name:  "a chain under the client's ?7l is bracketed",
			chunk: "\x1b[1;1Hef",
			want:  "\x1b[?7h\x1b[1;1H\x1b[Kef" + x20[2:] + "cdxxx\x1b[K\x1b[?7l\x1b[1;3H",
		},
		{name: "a tail alone is not", chunk: "\x1b[2;1Hgh", want: "\x1b[2;1Hghxxx\x1b[K\x1b[2;3H"},
		{name: "nor is a lone row", chunk: "\x1b[4;1Hlone", want: "\x1b[4;1H\x1b[Klone\x1b[4;5H"},
	}
	for _, f := range frames {
		m.Write([]byte(f.chunk))
		data, needKeyframe := e.Emit(m)
		require.False(t, needKeyframe, f.name)
		require.Equal(t, f.want, string(data), f.name)
	}
}

func TestEmitter_WrapFlagFlipEmitsOnce(t *testing.T) {
	m, _ := newTestModel(t, 20, 6)
	m.Write([]byte(strings.Repeat("x", 20) + "\r\nyyy"))
	e := New()
	e.Prime(m)

	m.Write([]byte("\x1b[1;1H" + strings.Repeat("x", 20) + "yyy"))
	data, _ := e.Emit(m)
	require.Equal(t, "\x1b[1;1H\x1b[K"+strings.Repeat("x", 20)+"yyy\x1b[K\x1b[2;4H", string(data))
	data, _ = e.Emit(m)
	require.Empty(t, data, "the client already holds the flag")
}

func TestEmitter_ChainLiftsTheScrollRegionItCrosses(t *testing.T) {
	m, _ := newTestModel(t, 20, 6)
	m.Write([]byte("\r\n\r\n\r\n" + strings.Repeat("x", 25) + "\x1b[1;4r"))
	e := New()
	e.Prime(m)

	frames := []struct {
		name, chunk, want string
	}{
		{
			name:  "a chain across the region's bottom",
			chunk: "\x1b[4;3HZ",
			want:  "\x1b[;r\x1b[4;1H\x1b[KxxZ" + strings.Repeat("x", 17) + "xxxxx\x1b[K\x1b[1;4r\x1b[4;4H",
		},
		{name: "a tail below the region's bottom", chunk: "\x1b[5;3HZ", want: "\x1b[5;1HxxZxx\x1b[K\x1b[5;4H"},
		{
			name:  "a chain inside the region",
			chunk: "\x1b[1;1H" + strings.Repeat("y", 25),
			want:  "\x1b[1;1H\x1b[K" + strings.Repeat("y", 20) + "yyyyy\x1b[K\x1b[2;6H",
		},
	}
	for _, f := range frames {
		m.Write([]byte(f.chunk))
		data, needKeyframe := e.Emit(m)
		require.False(t, needKeyframe, f.name)
		require.Equal(t, f.want, string(data), f.name)
	}
}

func TestEmitter_ChainRewrittenFromItsFirstChangedRow(t *testing.T) {
	m, _ := newTestModel(t, 20, 6)
	m.Write([]byte(strings.Repeat("x", 110)))
	e := New()
	e.Prime(m)
	x20 := strings.Repeat("x", 20)

	frames := []struct {
		name, chunk, want string
	}{
		{name: "a key typed at the end of a screen-tall chain", chunk: "y", want: "\x1b[6;1Hxxxxxxxxxxy\x1b[K\x1b[6;12H"},
		{
			name:  "an edit in a middle row",
			chunk: "\x1b[3;5HZ",
			want:  "\x1b[3;1HxxxxZ" + strings.Repeat("x", 15) + x20 + x20 + "xxxxxxxxxxy\x1b[K\x1b[3;6H",
		},
	}
	for _, f := range frames {
		m.Write([]byte(f.chunk))
		data, needKeyframe := e.Emit(m)
		require.False(t, needKeyframe, f.name)
		require.Equal(t, f.want, string(data), f.name)
	}
}

func TestEmit_ScrollingDoesNotReallocateViewportRows(t *testing.T) {
	const cols, rows = 80, 24
	m, _ := newTestModel(t, cols, rows)
	e := New()
	m.Write([]byte("seed"))
	e.Prime(m)

	line := make([]byte, 0, cols+2)
	for i := 0; i < cols; i++ {
		line = append(line, 'x')
	}
	line = append(line, '\r', '\n')

	const iterations = 200
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for i := 0; i < iterations; i++ {
		m.Write(line)
		e.Emit(m)
	}
	runtime.ReadMemStats(&after)

	perScroll := float64(after.TotalAlloc-before.TotalAlloc) / iterations
	ceiling := float64(rows*cols) * float64(unsafe.Sizeof(uv.Cell{})) / 2
	if perScroll >= ceiling {
		t.Errorf("Emit allocates %.0f B per scrolled line; want < %.0f B "+
			"(the viewport's cell slices are being reallocated every emit — "+
			"has the scroll invalidation marker regressed to nil?)", perScroll, ceiling)
	}
	t.Logf("bytes allocated per scrolled line: %.0f (ceiling %.0f)", perScroll, ceiling)
}

func TestEmit_NoChangeWithChainsAllocatesNoMore(t *testing.T) {
	allocs := func(content string) float64 {
		m, _ := newTestModel(t, 80, 24)
		m.Write([]byte(content))
		e := New()
		e.Prime(m)
		if data, _ := e.Emit(m); len(data) > 0 {
			t.Fatalf("a no-change Emit wrote %q", data)
		}
		return testing.AllocsPerRun(100, func() { e.Emit(m) })
	}
	plain := allocs("hello")
	chained := allocs(strings.Repeat("x", 80*30))
	if chained > plain {
		t.Errorf("a no-change Emit allocates %.0f times holding chains, %.0f without", chained, plain)
	}
	t.Logf("no-change Emit allocations: %.0f with chains, %.0f without", chained, plain)
}

func BenchmarkDiffEcho(b *testing.B) {
	m := model.New(170, 50, 1000)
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
	m := model.New(170, 50, 1000)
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
	m := model.New(170, 50, 10000)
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
	line := make([]byte, cols)
	for i := range line {
		line[i] = ch
	}
	for y := 0; y < rows; y++ {
		out = append(out, []byte(fmt.Sprintf("\x1b[%d;1H", y+1))...)
		out = append(out, line...)
	}
	return out
}

const wrapTestURL = "https://example.com/docs/guide/getting-started?ref=crowbar"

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
	m := model.New(c.cols, c.rows, c.sb)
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
	e render.Emitter,
	ser render.Serializer,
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

func scrollBurst(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		if i > 1 {
			b.WriteString("\r\n")
		}
		fmt.Fprintf(&b, "line-%d", i)
	}
	return b.String()
}

func TestConformance_MultiBatchScrollBurst(t *testing.T) {
	m, ser := newTestModel(t, 20, 6)
	sim := newClientSim(t, 20, 6, 200)
	t.Cleanup(func() { sim.m.Close() })
	e := New()

	conformanceStep(t, m, e, ser, sim, []byte("start"))

	needKeyframe := conformanceStep(t, m, e, ser, sim, []byte(scrollBurst(20)))
	require.False(t, needKeyframe,
		"scroll burst must be served by the diff path (writeScrollbackDelta), not a keyframe redraw")

	wantSB := scrollbackStrings(m)
	require.NotEmpty(t, wantSB, "burst must have committed scrollback lines to actually exercise the batching loop")
	require.Equal(t, wantSB, scrollbackStrings(sim.m),
		"client scrollback must match the model's after a multi-batch diff replay")
}

func TestConformance_RingFullStreaming(t *testing.T) {
	const cols, rows, cap = 20, 4, 8
	m := model.New(cols, rows, cap)
	ser := serialize.Func(serialize.VT)
	t.Cleanup(func() { m.Close() })
	sim := newClientSim(t, cols, rows, cap)
	t.Cleanup(func() { sim.m.Close() })
	e := New()

	conformanceStep(t, m, e, ser, sim, []byte("start"))

	for batch := 0; batch < 6; batch++ {
		var chunk strings.Builder
		for i := 0; i < 5; i++ {
			fmt.Fprintf(&chunk, "b%d-l%d\r\n", batch, i)
		}
		conformanceStep(t, m, e, ser, sim, []byte(chunk.String()))
		require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m),
			"client scrollback diverged from model after batch %d (ring rotation not tracked)", batch)
	}
	vm := vtOf(m)
	require.Equal(t, cap, vm.Emulator().ScrollbackLen(), "test setup: ring must be saturated at cap")
}

func TestConformance_RegionActiveScroll(t *testing.T) {
	const cols, rows = 20, 6
	m, ser := newTestModel(t, cols, rows)
	sim := newClientSim(t, cols, rows, 200)
	t.Cleanup(func() { sim.m.Close() })
	e := New()

	conformanceStep(t, m, e, ser, sim, []byte("\x1b[1;4r"))

	sawKeyframe := false
	for i := 0; i < 4; i++ {
		chunk := fmt.Sprintf("\x1b[1;1Hu%d-a\r\nu%d-b\r\nu%d-c\r\nu%d-d\r\nu%d-e\r\nu%d-f", i, i, i, i, i, i)
		if conformanceStep(t, m, e, ser, sim, []byte(chunk)) {
			sawKeyframe = true
		}
	}
	require.True(t, sawKeyframe,
		"a scroll under an active scroll region must force a keyframe (Finding B)")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m),
		"client scrollback must match the model after the region-active scroll resync")
}

func TestConformance_UnsaturatedRingBlankTailMisanchor(t *testing.T) {
	const cols, rows, cap = 20, 4, 1000
	m := model.New(cols, rows, cap)
	ser := serialize.Func(serialize.VT)
	t.Cleanup(func() { m.Close() })
	sim := newClientSim(t, cols, rows, cap)
	t.Cleanup(func() { sim.m.Close() })
	e := New()

	conformanceStep(t, m, e, ser, sim, []byte("start"))

	needKeyframe := conformanceStep(t, m, e, ser, sim,
		[]byte("\r\np1\r\np2\r\np3\r\n\r\np5\r\np6\r\np7\r\np8"))
	require.False(t, needKeyframe, "setup batch must be served by the diff path")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m),
		"setup batch: client scrollback must match the model")
	require.Less(t, vtOf(m).Emulator().ScrollbackLen(), cap, "test setup: ring must stay unsaturated")

	needKeyframe = conformanceStep(t, m, e, ser, sim,
		[]byte("\r\nf1\r\nf2\r\nf3\r\nf4\r\nb1\r\nb2\r\n\r\nD1\r\nD2\r\nD3\r\nD4"))
	require.False(t, needKeyframe, "probe batch must be served by the diff path")
	require.Less(t, vtOf(m).Emulator().ScrollbackLen(), cap, "test setup: ring must still be unsaturated")

	wantSB := scrollbackStrings(m)
	require.Len(t, wantSB, 16, "test setup: expected exactly 16 committed scrollback lines")
	require.Equal(t, wantSB, scrollbackStrings(sim.m),
		"client scrollback must track the model on an unsaturated ring even when the "+
			"newly committed batch ends in a line that duplicates the prior tail's content")
}

func TestConformance_AltScreenRoundTripOnSaturatedRing(t *testing.T) {
	const cols, rows, capLines = 20, 4, 8
	m := model.New(cols, rows, capLines)
	ser := serialize.Func(serialize.VT)
	t.Cleanup(func() { m.Close() })
	sim := newClientSim(t, cols, rows, capLines)
	t.Cleanup(func() { sim.m.Close() })
	e := New()

	conformanceStep(t, m, e, ser, sim, []byte("start"))

	var fill strings.Builder
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&fill, "pre-%02d\r\n", i)
	}
	conformanceStep(t, m, e, ser, sim, []byte(fill.String()))
	require.Equal(t, capLines, vtOf(m).Emulator().ScrollbackLen(),
		"test setup: ring must be saturated before the alt round-trip")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m),
		"scrollback must match after saturating the ring")

	require.True(t, conformanceStep(t, m, e, ser, sim, []byte("\x1b[?1049h")),
		"entering alt must force a keyframe")
	conformanceStep(t, m, e, ser, sim, []byte("\x1b[2;3HALT-FRAME"))
	require.True(t, conformanceStep(t, m, e, ser, sim, []byte("\x1b[?1049l")),
		"exiting alt must force a keyframe")

	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m),
		"primary scrollback must survive the alt round-trip intact")

	var more strings.Builder
	for i := 0; i < 6; i++ {
		fmt.Fprintf(&more, "post-%02d\r\n", i)
	}
	conformanceStep(t, m, e, ser, sim, []byte(more.String()))

	require.Equal(t, capLines, vtOf(m).Emulator().ScrollbackLen(), "ring must stay saturated")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m),
		"client scrollback must equal the model's after an alt round-trip on a saturated ring")
}

func TestConformance_RandomizedByteSplits(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	atoms := []string{
		"x", "yz", " ", "\r\n", "\x1b[1;1H", "\x1b[3;5H", "\x1b[31m", "\x1b[0m",
		"\x1b[2J", "\x1b[K", "long-run-of-text ", "\t", "\x1b[?25l", "\x1b[?25h",
	}
	m, ser := newTestModel(t, 24, 8)
	sim := newClientSim(t, 24, 8, 200)
	t.Cleanup(func() { sim.m.Close() })
	e := New()

	var pending []byte
	for i := 0; i < 400; i++ {
		pending = append(pending, atoms[rng.Intn(len(atoms))]...)
		pending = feedSplits(t, rng, m, e, ser, sim, pending)
	}
}

func feedSplits(
	t *testing.T,
	rng *rand.Rand,
	m screen.Screen,
	e render.Emitter,
	ser render.Serializer,
	sim *clientSim,
	pending []byte,
) []byte {
	t.Helper()
	for len(pending) > 0 {
		n := 1 + rng.Intn(len(pending))
		conformanceStep(t, m, e, ser, sim, pending[:n])
		pending = pending[n:]
		if rng.Intn(3) == 0 {
			break
		}
	}
	return pending
}

func newWrapConformance(
	t *testing.T,
) (
	screen.Screen,
	render.Serializer,
	*clientSim,
	render.Emitter,
) {
	t.Helper()
	m, ser := newTestModel(t, 20, 6)
	sim := newClientSim(t, 20, 6, 200)
	t.Cleanup(func() { sim.m.Close() })
	e := New()
	conformanceStep(t, m, e, ser, sim, []byte("start"))
	return m, ser, sim, e
}

func TestConformance_WrappedChainsUnderScroll(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)

	straddles := 0
	for i := 0; i < 30; i++ {
		line := strings.Repeat(string(rune('a'+i%26)), 25+i*8%21)
		require.False(t, conformanceStep(t, m, e, ser, sim, []byte("\r\n"+line)), "chunk %d takes the diff path", i)
		require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m), "scrollback after chunk %d", i)
		if asVT(t, m).Emulator().RowWrapped(0) {
			straddles++
		}
	}
	require.NotZero(t, straddles, "test setup: a chain must straddle the scrollback boundary")
}

func TestConformance_WrappedChainStraddlesScrollback(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)

	steps := []struct {
		name, chunk, flags string
	}{
		{
			name:  "the head commits, the tail stays on the top row",
			chunk: "\r\n0123456789012345678 xxxxx" + strings.Repeat("\r\n", 5),
			flags: "grid T F F F F F | scrollback F F",
		},
		{name: "the tail is edited on the top row", chunk: "\x1b[1;6Hmore\x1b[6;1H", flags: "grid T F F F F F | scrollback F F"},
		{name: "the tail commits", chunk: "\r\n", flags: "grid F F F F F F | scrollback F F T"},
		{
			name:  "a tail erased blank by EL 1 stays on the top row",
			chunk: strings.Repeat("y", 25) + "\x1b[1K" + strings.Repeat("\r\n", 5),
			flags: "grid T F F F F F | scrollback F F T F F F F F F",
		},
		{
			name:  "EL 2 ends the top row's wrap",
			chunk: "\x1b[1;1H\x1b[2Kplain\x1b[6;1H",
			flags: "grid F F F F F F | scrollback F F T F F F F F F",
		},
	}
	for _, s := range steps {
		require.False(t, conformanceStep(t, m, e, ser, sim, []byte(s.chunk)), "%s: the diff path", s.name)
		require.Equal(t, s.flags, wrapFlags(t, m), "test setup: %s", s.name)
		require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m), s.name)
	}
}

func TestConformance_WrappedBurstSpansBatches(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)

	var lines []string
	for _, n := range []int{25, 30, 45, 41, 35, 50, 3, 3, 3, 3, 3, 3} {
		lines = append(lines, strings.Repeat(string(rune('a'+len(lines))), n))
	}
	lines[1] = "0123456789012345678 " + lines[1][20:]
	require.False(t, conformanceStep(t, m, e, ser, sim, []byte("\r\n"+strings.Join(lines, "\r\n"))), "the diff path")
	require.Equal(t, "grid F F F F F F | scrollback F F T F T F T T F T T F T F T T",
		wrapFlags(t, m), "test setup: chains cross every batch boundary")
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m))
}

func TestConformance_WrappedChainScrollsUnderAutowrapOff(t *testing.T) {
	m, ser, sim, e := newWrapConformance(t)

	for _, chunk := range []string{
		"\r\n0123456789abcdefghijKLMNO\r\nABCDEFGHIJklmnopqrstuvwxy",
		"\x1b[?7l",
		"\r\n\r\n\r\n",
		"\r\n\r\n\r\n",
	} {
		require.False(t, conformanceStep(t, m, e, ser, sim, []byte(chunk)), "%q takes the diff path", chunk)
		require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m), "scrollback after %q", chunk)
	}
	require.Equal(t, "grid F F F F F F | scrollback F F T F T", wrapFlags(t, m), "test setup")
}

func TestConformance_WrappedChainTallerThanViewport(t *testing.T) {
	m, _, sim, e := newWrapConformance(t)

	steps := []struct {
		name, chunk, flags string
	}{
		{
			name:  "fourteen lines of one chain commit at once",
			chunk: "\r\n" + strings.Repeat("x", 400),
			flags: "grid T T T T T T | scrollback F F T T T T T T T T T T T T T",
		},
		{
			name:  "a viewport of lines commits and the top row still continues them",
			chunk: strings.Repeat("y", 120),
			flags: "grid T T T T T T | scrollback F F T T T T T T T T T T T T T T T T T T T",
		},
	}
	for _, s := range steps {
		m.Write([]byte(s.chunk))
		data, needKeyframe := e.Emit(m)
		require.False(t, needKeyframe, "%s: a tall chain adds no keyframe trigger", s.name)
		sim.patch(data)
		require.Equal(t, gridString(m), gridString(sim.m), s.name)
		require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m), s.name)
		require.Equal(t, s.flags, wrapFlags(t, m), "test setup: %s", s.name)
		require.Equal(t, s.flags, wrapFlags(t, sim.m), "%s: the client's wrap bits", s.name)
	}
}

func TestConformance_WrappedChainOnOneRow(t *testing.T) {
	m := model.New(20, 1, 200)
	ser := serialize.Func(serialize.VT)
	t.Cleanup(m.Close)
	sim := newClientSim(t, 20, 1, 200)
	t.Cleanup(func() { sim.m.Close() })
	e := New()
	conformanceStep(t, m, e, ser, sim, []byte("start"))

	m.Write([]byte("\r\n" + strings.Repeat("x", 45)))
	data, needKeyframe := e.Emit(m)
	require.False(t, needKeyframe)
	sim.patch(data)
	require.Equal(t, gridString(m), gridString(sim.m))
	require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m))
	require.Equal(t, "grid T | scrollback F F T", wrapFlags(t, m), "test setup")
	require.Equal(t, "grid T | scrollback F F T", wrapFlags(t, sim.m))
	again, _ := e.Emit(m)
	require.Empty(t, string(again), "the client holds the top row's flag, so nothing is rewritten")
}

func TestConformance_RandomizedWrapWalk(t *testing.T) {
	steps, wrappedChecks := 0, 0
	for seed := int64(1); seed <= 400; seed++ {
		n, w := walkSeed(t, seed, wrapOnlyMode())
		steps, wrappedChecks = steps+n, wrappedChecks+w
	}
	require.NotZero(t, wrappedChecks, "test setup: the walk compares wrap bits while lines wrap")
	t.Logf("%d steps, %d wrap-bit comparisons with a wrapped line", steps, wrappedChecks)
}

type walkMode struct {
	resizes func(rng *rand.Rand) bool
	audit   func(t *testing.T, m screen.Screen, where string)
}

func wrapOnlyMode() walkMode {
	return walkMode{
		resizes: func(*rand.Rand) bool { return false },
		audit: func(
			*testing.T,
			screen.Screen,
			string,
		) {
		},
	}
}

func resizingMode() walkMode {
	return walkMode{
		resizes: func(rng *rand.Rand) bool { return rng.Intn(6) == 0 },
		audit:   assertSound,
	}
}

func walkSeed(
	t *testing.T,
	seed int64,
	mode walkMode,
) (
	steps int,
	wrappedChecks int,
) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	cols, rows := 5+rng.Intn(10), 3+rng.Intn(5)
	m := model.New(cols, rows, 1000)
	ser := serialize.Func(serialize.VT)
	defer m.Close()
	sim := newClientSim(t, cols, rows, 1000)
	defer func() { sim.m.Close() }()
	e := New()
	var chunks []string
	for ; steps < 60; steps++ {
		var chunk string
		chunk, cols, rows = walkStep(rng, mode, m, sim, cols, rows)
		chunks = append(chunks, chunk)
		where := fmt.Sprintf("seed %d at %dx%d after %q", seed, cols, rows, chunks)
		data, needKeyframe := e.Emit(m)
		if needKeyframe {
			sim.redraw(ser.Serialize(m))
			e.Prime(m)
		}
		sim.patch(data)
		require.Equal(t, gridString(m), gridString(sim.m), where)
		require.Equal(t, scrollbackStrings(m), scrollbackStrings(sim.m), where)
		again, needKeyframe := e.Emit(m)
		require.False(t, needKeyframe, where)
		require.Empty(t, string(again), "a second Emit rewrites nothing: %s", where)
		want := wrapFlags(t, m)
		require.Equal(t, want, wrapFlags(t, sim.m), where)
		mode.audit(t, m, where)
		if strings.Contains(want, "T") {
			wrappedChecks++
		}
	}
	return steps, wrappedChecks
}

func walkStep(
	rng *rand.Rand,
	mode walkMode,
	m screen.Screen,
	sim *clientSim,
	cols int,
	rows int,
) (
	chunk string,
	newCols int,
	newRows int,
) {
	if !mode.resizes(rng) {
		chunk = wrapWalkChunk(rng, cols, rows)
		m.Write([]byte(chunk))
		return chunk, cols, rows
	}
	newCols, newRows = 2+rng.Intn(19), 1+rng.Intn(8)
	m.Resize(newCols, newRows)
	sim.resize(newCols, newRows)
	return fmt.Sprintf("<resize %dx%d>", newCols, newRows), newCols, newRows
}

func wrapWalkChunk(
	rng *rand.Rand,
	cols int,
	rows int,
) string {
	pick := func(s ...string) string { return s[rng.Intn(len(s))] }
	row := fmt.Sprintf("\x1b[%d;1H", 1+rng.Intn(rows))
	switch rng.Intn(16) {
	case 0, 1, 2, 3:
		return walkText(rng, cols*(rows-2))
	case 4, 5:
		return "\r\n" + walkText(rng, cols*(rows-2))
	case 6:
		return "\r\n"
	case 7, 8:
		return fmt.Sprintf("\x1b[%d;%dH", 1+rng.Intn(rows), 1+rng.Intn(cols)) + walkText(rng, cols)
	case 9:
		return fmt.Sprintf("\x1b[%d;%dH", rows, 1+rng.Intn(cols)) + walkText(rng, 2*cols)
	case 10:
		return pick("\x1b[K", "\x1b[1K", "\x1b[2K", row+"\x1b[K", row+"\x1b[2K", row+"\x1b[J")
	case 11:
		return pick("\x1b[?7l", "\x1b[?7h")
	case 12:
		return row + pick("\x1b[L", "\x1b[M", "\x1b[2L", "\x1b[2M")
	case 13:
		return pick("\x1b[S", "\x1b[T", "\x1bM")
	case 14:
		return pick(fmt.Sprintf("\x1b[%d;%dr", 1+rng.Intn(2), rows-1-rng.Intn(2)), "\x1b[r")
	default:
		return walkBurst(rng, cols, rows)
	}
}

func walkBurst(
	rng *rand.Rand,
	cols int,
	rows int,
) string {
	var b strings.Builder
	for n := 2 + rng.Intn(rows+2); n > 0; n-- {
		b.WriteString("\r\n" + walkText(rng, cols*(rows-2)))
	}
	return b.String()
}

func walkText(
	rng *rand.Rand,
	n int,
) string {
	text := make([]byte, 1+rng.Intn(max(n, 1)))
	for i := range text {
		text[i] = "abcdefghijklmnopqrstuvwxyz        "[rng.Intn(30)]
	}
	return string(text)
}

const xtermFixturePath = "testdata/xterm-wrapped-links.json"

const updateXtermFixtureEnv = "UPDATE_XTERM_FIXTURES"

type xtermScenario struct {
	Name     string   `json:"name"`
	Live     []string `json:"live"`
	Keyframe string   `json:"keyframe"`
}

func TestConformance_XtermReplayFixture(t *testing.T) {
	head := "\r\n\r\n\r\n\r\nsee " + wrapTestURL
	scenarios := []struct {
		name   string
		chunks []string
	}{
		{name: "softWrap", chunks: []string{"see " + wrapTestURL}},
		{name: "hardBreak", chunks: []string{"see " + wrapTestURL[:36] + "\r\n" + wrapTestURL[36:]}},
		{name: "headInScrollback", chunks: []string{head, strings.Repeat("\r\n", 5)}},
		{name: "chainInScrollback", chunks: []string{head, strings.Repeat("\r\n", 5), "\r\n"}},
	}
	fixture := struct {
		Cols      int             `json:"cols"`
		Rows      int             `json:"rows"`
		Scenarios []xtermScenario `json:"scenarios"`
	}{Cols: 40, Rows: 6}
	for _, sc := range scenarios {
		m, ser := newTestModel(t, fixture.Cols, fixture.Rows)
		e := New()
		got := xtermScenario{Name: sc.name, Live: []string{string(ser.Serialize(m))}}
		e.Prime(m)
		for _, chunk := range sc.chunks {
			m.Write([]byte(chunk))
			data, needKeyframe := e.Emit(m)
			require.False(t, needKeyframe, "%s: %q takes the diff path", sc.name, chunk)
			got.Live = append(got.Live, string(data))
		}
		got.Keyframe = string(ser.Serialize(m))
		fixture.Scenarios = append(fixture.Scenarios, got)
	}
	encoded, err := json.MarshalIndent(fixture, "", "  ")
	require.NoError(t, err)
	encoded = append(encoded, '\n')
	if os.Getenv(updateXtermFixtureEnv) != "" {
		require.NoError(t, os.WriteFile(xtermFixturePath, encoded, 0o600))
	}
	want, err := os.ReadFile(xtermFixturePath)
	require.NoError(t, err)
	require.Equal(t, string(want), string(encoded), "the wire changed: rerun with UPDATE_XTERM_FIXTURES=1, then the web link tests")
}

func resizeStep(
	t *testing.T,
	m screen.Screen,
	e render.Emitter,
	ser render.Serializer,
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

func logicalLines(
	t *testing.T,
	m screen.Screen,
) (lines []string) {
	t.Helper()
	emu := asVT(t, m).Emulator()
	add := func(
		text string,
		wrapped bool,
	) {
		if wrapped && len(lines) > 0 {
			lines[len(lines)-1] += text
			return
		}
		lines = append(lines, text)
	}
	for i := 0; i < emu.ScrollbackLen(); i++ {
		add(padText(emu.ScrollbackLine(i), emu.Width()), emu.ScrollbackRowWrapped(i))
	}
	for y := 0; y < emu.Height(); y++ {
		add(plainText(line.SnapshotRowInto(emu, nil, emu.Width(), y)), emu.RowWrapped(y))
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
		m := model.New(sc.Cols, sc.Rows, sc.Scrollback)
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
	reader, _ := m.Input.(trait.ScreenReader)
	return reader.ScreenText()
}
