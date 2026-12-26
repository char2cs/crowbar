package placement_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
)

const original = "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\n"

type sideFiles struct {
	current map[string]string
	base    map[string]string
	reads   int
}

func (f *sideFiles) Opened() func(path string) (
	texts source.Texts,
	err error,
) {
	return f.texts
}

func (f *sideFiles) texts(path string) (
	texts source.Texts,
	err error,
) {
	f.reads++
	if text, present := f.current[path]; present {
		texts.New = &text
	}
	if text, present := f.base[path]; present {
		texts.Old = &text
	}
	return texts, nil
}

func comment(
	files *sideFiles,
	side discussion.Side,
	start int,
	end int,
) discussion.Thread {
	return placement.Anchored(files, discussion.Thread{
		FilePath:   "a.go",
		LineNumber: end,
		StartLine:  start,
		EndLine:    end,
		Side:       side,
	})
}

func placed(
	files *sideFiles,
	thread discussion.Thread,
) []int {
	got := placement.Threads(files, []discussion.Thread{thread})[0]
	return []int{got.StartLine, got.EndLine, got.LineNumber}
}

func requireLines(
	t *testing.T,
	got []int,
	start int,
	end int,
) {
	t.Helper()
	want := []int{start, end, end}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %v, want %v", got, want)
	}
}

func TestThreadsFollowTheCommentedLines(t *testing.T) {
	cases := []struct {
		name  string
		after string
		start int
		end   int
	}{
		{name: "unchanged", after: original, start: 4, end: 5},
		{name: "inserted above", after: "new\nnew\n" + original, start: 6, end: 7},
		{name: "removed above", after: strings.TrimPrefix(original, "one\ntwo\n"), start: 2, end: 3},
		{name: "moved", after: "four\nfive\none\ntwo\nthree\nsix\nseven\neight\n", start: 1, end: 2},
		{name: "context changed", after: "x\nfour\nfive\ny\n", start: 2, end: 3},
		{name: "edited", after: "one\ntwo\nthree\nFOUR\nfive\nsix\n", start: 4, end: 5},
		{name: "never past the end", after: "a\nb\nc\n", start: 3, end: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := &sideFiles{current: map[string]string{"a.go": original}}
			thread := comment(files, discussion.SideRight, 4, 5)
			files.current["a.go"] = tc.after

			requireLines(t, placed(files, thread), tc.start, tc.end)
		})
	}
}

func TestThreadsPickTheNearestOfTwoEqualTexts(t *testing.T) {
	block := "p\nq\nr\nsame\ns\nt\nu\n"
	cases := []struct {
		name  string
		after string
		line  int
	}{
		{name: "nearest", after: "x\n" + block + block, line: 5},
		{name: "equal distance goes above", after: "x\nx\nsame\nx\nsame\n", line: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := &sideFiles{current: map[string]string{"a.go": block}}
			thread := comment(files, discussion.SideRight, 4, 4)
			files.current["a.go"] = tc.after

			requireLines(t, placed(files, thread), tc.line, tc.line)
		})
	}
}

func TestThreadsMoveABraceOnlyWithItsContext(t *testing.T) {
	files := &sideFiles{current: map[string]string{"a.go": "a\nb\n}\nc\n"}}
	thread := comment(files, discussion.SideRight, 3, 3)
	files.current["a.go"] = "}\nx\ny\nz\nw\n"

	requireLines(t, placed(files, thread), 3, 3)
}

func TestThreadsReadTheOldSideFromTheOldText(t *testing.T) {
	files := &sideFiles{base: map[string]string{"a.go": original}}
	thread := comment(files, discussion.SideLeft, 4, 4)
	files.base["a.go"] = "new\n" + original

	requireLines(t, placed(files, thread), 5, 5)
}

func TestThreadsKeepTheirLinesWithoutAnAnchorOrAFile(t *testing.T) {
	files := &sideFiles{}
	bare := comment(files, discussion.SideRight, 4, 4)
	files.current = map[string]string{"a.go": "new\n" + original}
	requireLines(t, placed(files, bare), 4, 4)

	anchored := comment(files, discussion.SideRight, 4, 4)
	delete(files.current, "a.go")
	requireLines(t, placed(files, anchored), 4, 4)
}

func TestThreadsFollowALongRangeByItsEnds(t *testing.T) {
	var lines []string
	for i := range 100 {
		lines = append(lines, strings.Repeat("l", i+1))
	}
	text := strings.Join(lines, "\n")
	files := &sideFiles{current: map[string]string{"a.go": text}}
	thread := comment(files, discussion.SideRight, 10, 80)
	files.current["a.go"] = "new\n" + text

	requireLines(t, placed(files, thread), 11, 81)
}

func TestThreadsReadEachFileOnce(t *testing.T) {
	files := &sideFiles{current: map[string]string{"a.go": original}}
	first := comment(files, discussion.SideRight, 4, 4)
	second := comment(files, discussion.SideRight, 5, 5)
	files.reads = 0

	placement.Threads(files, []discussion.Thread{first, second})

	if files.reads != 1 {
		t.Fatalf("reads = %d, want 1", files.reads)
	}
}
