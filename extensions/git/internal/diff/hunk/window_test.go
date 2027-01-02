package hunk_test

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	patch     = "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,3 +1,3 @@\n a\n-b\n+c\n d\n"
	chunkSize = 7
)

func windowOf(
	t *testing.T,
	text string,
	span hunk.Span,
) hunk.Patch {
	t.Helper()
	window := hunk.NewWindow(span)
	for rest := text; rest != ""; {
		size := min(chunkSize, len(rest))
		_, err := window.Write([]byte(rest[:size]))
		if errors.Is(err, output.ErrEnough) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		rest = rest[size:]
	}
	return window.Patch()
}

type windowCase struct {
	name string
	text string
	span hunk.Span
	want hunk.Patch
}

func (tc windowCase) run(t *testing.T) {
	if got := windowOf(t, tc.text, tc.span); got != tc.want {
		t.Fatalf("window = %+v, want %+v", got, tc.want)
	}
}

func TestWindow(t *testing.T) {
	const top = "diff --git a/f b/f\n"
	cases := []windowCase{
		{name: "unlimited", text: patch, want: hunk.Patch{Text: patch, Lines: 8}},
		{name: "fits", text: patch, span: hunk.Span{MaxLines: 8}, want: hunk.Patch{Text: patch, Lines: 8}},
		{name: "empty", span: hunk.Span{MaxLines: 5}},
		{
			name: "cuts a hunk after its last whole change",
			text: patch,
			span: hunk.Span{MaxLines: 7},
			want: hunk.Patch{Text: "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n", Lines: 7, Truncated: true, Next: 7},
		},
		{
			name: "drops a hunk with no room for a line",
			text: top + "@@ -1,3 +1,3 @@\n-a\n+b\n c\n d\n",
			span: hunk.Span{MaxLines: 2},
			want: hunk.Patch{Text: top, Lines: 1, Truncated: true, Next: 1},
		},
		{
			name: "drops a hunk when only context fits",
			text: top + "@@ -1,3 +1,3 @@\n a\n b\n-c\n+d\n",
			span: hunk.Span{MaxLines: 4},
			want: hunk.Patch{Text: top, Lines: 1, Truncated: true, Next: 1},
		},
		{
			name: "an added line counts only on the new side",
			text: top + "@@ -1,2 +1,3 @@ func f()\n+a\n b\n c\n",
			span: hunk.Span{MaxLines: 3},
			want: hunk.Patch{Text: top + "@@ -1,0 +1,1 @@ func f()\n+a\n", Lines: 3, Truncated: true, Next: 3},
		},
		{
			name: "goes on inside a hunk",
			text: patch,
			span: hunk.Span{Offset: 6},
			want: hunk.Patch{Text: "@@ -3,1 +2,2 @@\n+c\n d\n", Lines: 2},
		},
		{
			name: "goes on at a hunk",
			text: patch,
			span: hunk.Span{Offset: 3},
			want: hunk.Patch{Text: "@@ -1,3 +1,3 @@\n a\n-b\n+c\n d\n", Lines: 5},
		},
		{
			name: "keeps the end-of-file note with its line",
			text: top + "@@ -1,2 +1,1 @@\n-a\n-b\n\\ No newline at end of file\n+c\n",
			span: hunk.Span{MaxLines: 4},
			want: hunk.Patch{Text: top + "@@ -1,2 +1,0 @@\n-a\n-b\n\\ No newline at end of file\n", Lines: 5, Truncated: true, Next: 5},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func longPatch() string {
	var text strings.Builder
	text.WriteString("diff --git a/f b/f\n--- a/f\n+++ b/f\n")
	for at := range 3 {
		fmt.Fprintf(&text, "@@ -%d,26 +%d,46 @@ part %d\n a\n b\n c\n", at*100+1, at*120+1, at)
		text.WriteString(strings.Repeat("-gone\n", 20) + strings.Repeat("+new\n", 40) + " x\n y\n z\n")
	}
	return text.String()
}

func bodyOf(text string) (body []string) {
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, "@@ ") {
			body = append(body, line)
		}
	}
	return body
}

type piecesCase struct {
	size int
}

func (tc piecesCase) run(t *testing.T) {
	whole := longPatch()
	var joined strings.Builder
	span := hunk.Span{MaxLines: tc.size}
	for {
		piece := windowOf(t, whole, span)
		joined.WriteString(piece.Text)
		if !piece.Truncated {
			break
		}
		span.Offset = piece.Next
	}
	if got, want := bodyOf(joined.String()), bodyOf(whole); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("pieces of %d lines lost or repeated lines", tc.size)
	}
	requireContinuous(t, joined.String())
}

func requireContinuous(
	t *testing.T,
	joined string,
) {
	t.Helper()
	want := scan.HunkShape{OldLines: 78, NewLines: 138}
	got := scan.HunkShape{}
	end := scan.HunkShape{}
	reading := scan.NewPage(1)
	if _, err := reading.Write([]byte(joined)); err != nil {
		t.Fatal(err)
	}
	for _, shape := range reading.Page().Files[0].Hunks {
		if shape.OldStart < end.OldStart || shape.NewStart < end.NewStart {
			t.Fatalf("hunk %+v starts before %+v ends", shape, end)
		}
		got.OldLines, got.NewLines = got.OldLines+shape.OldLines, got.NewLines+shape.NewLines
		end = scan.HunkShape{OldStart: shape.OldStart + shape.OldLines, NewStart: shape.NewStart + shape.NewLines}
	}
	if got != want {
		t.Fatalf("joined hunks cover %+v, want %+v", got, want)
	}
}

func TestPiecesOfAPatchJoinIntoAllOfIt(t *testing.T) {
	for _, size := range []int{7, 10, 29, 66, 67, 68, 150, 500} {
		t.Run(fmt.Sprint(size), piecesCase{size: size}.run)
	}
}

func TestWindowEndsAPieceBeforeItIsTooManyBytes(t *testing.T) {
	line := "+" + strings.Repeat("x", 1<<19) + "\n"
	text := "diff --git a/f b/f\n@@ -0,0 +1,6 @@\n" + strings.Repeat(line, 6)
	window := hunk.NewWindow(hunk.Span{})

	_, err := window.Write([]byte(text))

	got := window.Patch()
	if !errors.Is(err, output.ErrEnough) || !got.Truncated {
		t.Fatalf("err = %v, truncated = %v", err, got.Truncated)
	}
	if len(got.Text) > 2<<20 || got.Next != 5 {
		t.Fatalf("%d bytes, next %d", len(got.Text), got.Next)
	}
}

func TestWindowRefusesALineTooLongToShow(t *testing.T) {
	window := hunk.NewWindow(hunk.Span{})

	_, err := window.Write([]byte("@@ -0,0 +1 @@\n+" + strings.Repeat("x", 3<<20) + "\n"))

	if !errors.Is(err, output.ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestRegression_WindowHandsALargePatchOverWithoutACopy(t *testing.T) {
	window := hunk.NewWindow(hunk.Span{})
	line := "+" + strings.Repeat("a", 1023) + "\n"
	_, err := window.Write([]byte("@@ -0,0 +1,1024 @@\n" + strings.Repeat(line, 1024)))
	if err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	patch := window.Patch()

	runtime.ReadMemStats(&after)
	if !strings.HasSuffix(patch.Text, line) {
		t.Fatalf("the patch has %d bytes", len(patch.Text))
	}
	if spent := after.TotalAlloc - before.TotalAlloc; spent > 1<<19 {
		t.Fatalf("handing over 1 MB took %d bytes", spent)
	}
}
