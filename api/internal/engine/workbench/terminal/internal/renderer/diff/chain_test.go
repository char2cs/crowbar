package diff

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"strings"
	"testing"
	"unsafe"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer/serialize"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/line"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/vtscreen"
)

func TestEmitter_SoftWrappedURLWrittenUnbroken(t *testing.T) {
	m := vtscreen.New(40, 6, 100)
	t.Cleanup(m.Close)
	e := New()
	e.Prime(m)

	m.Write([]byte("see " + wrapTestURL))
	data, needKeyframe := e.Emit(m)
	require.False(t, needKeyframe)
	assert.Contains(t, string(data), wrapTestURL)
}

func TestEmitter_ProgramHardBreakNotJoined(t *testing.T) {
	m := vtscreen.New(40, 6, 100)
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

const wrapTestURL = "https://example.com/docs/guide/getting-started?ref=crowbar"

func newWrapConformance(
	t *testing.T,
) (
	screen.Screen,
	serialize.Encoder,
	*clientSim,
	Emitter,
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
		text := strings.Repeat(string(rune('a'+i%26)), 25+i*8%21)
		require.False(t, conformanceStep(t, m, e, ser, sim, []byte("\r\n"+text)), "chunk %d takes the diff path", i)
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
	m := vtscreen.New(20, 1, 200)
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
	m := vtscreen.New(cols, rows, 1000)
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
