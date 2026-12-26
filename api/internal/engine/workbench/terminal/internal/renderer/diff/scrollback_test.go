package diff

import (
	"fmt"
	"hash/fnv"
	"math/rand"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/vtscreen"
)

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
	m := vtscreen.New(20, 5, capLines)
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
	m := vtscreen.New(cols, rows, cap)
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
	m := vtscreen.New(cols, rows, cap)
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
	m := vtscreen.New(cols, rows, capLines)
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
	e Emitter,
	ser serialize.Encoder,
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

func TestFnv64aMatchesStandardFNV1a(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "empty", data: nil},
		{name: "ascii", data: []byte("hello world")},
		{name: "binary", data: []byte{0x00, 0xff, 0x1b, 0x7f}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertFnvMatches(t, tt.data) })
	}
}

func assertFnvMatches(
	t *testing.T,
	data []byte,
) {
	t.Helper()
	std := fnv.New64a()
	if _, err := std.Write(data); err != nil {
		t.Fatalf("std fnv write: %v", err)
	}
	if got, want := fnv64a(data), std.Sum64(); got != want {
		t.Fatalf("fnv64a = %d, want %d", got, want)
	}
}
