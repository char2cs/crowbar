package emulator

import (
	"cmp"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
			vm := newVTModel(10, 4, cmp.Or(tc.maxLines, 100), newVTEmu)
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
		grid[y] = flagLetter(rowWrap(vm.emu.RowWrapped(y)))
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
		sb[i] = flagLetter(rowWrap(vm.emu.ScrollbackRowWrapped(i)))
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
	assert.Equal(t, want, strings.Join(scrollbackStrings(terminalModelOf(vm)), "|"), "scrollback text")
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
			vm := newVTModel(size[0], size[1], cmp.Or(tc.maxLines, 100), newVTEmu)
			t.Cleanup(vm.Close)
			vm.Write([]byte(tc.bytes))
			resizeEach(t, vm, tc.resizes)
			vm.Write([]byte(tc.after))
			require.False(t, vm.Degraded(), "the emulator must not panic")
			assert.Equal(t, tc.flags, wrapFlags(t, terminalModelOf(vm)), "wrap flags")
			assert.Equal(t, tc.history, strings.Join(scrollbackStrings(terminalModelOf(vm)), "|"), "scrollback text")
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
		vm := newVTModel(120, 40, 10000, newVTEmu)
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

func flagLetter(wrapped rowWrap) string {
	if wrapped {
		return "T"
	}
	return "F"
}
