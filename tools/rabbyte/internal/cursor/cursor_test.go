package cursor_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
)

func advance(
	src string,
	steps int,
) *cursor.Cursor {
	cur := cursor.New([]byte(src))
	cur.Skip(steps)
	return cur
}

func assertBytes(
	t *testing.T,
	cur *cursor.Cursor,
	here byte,
	ahead byte,
	behind byte,
) {
	t.Helper()
	got := string([]byte{cur.Byte(), cur.Ahead(1), cur.Behind()})
	want := string([]byte{here, ahead, behind})
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBytes(t *testing.T) {
	tests := []struct {
		name   string
		src    string
		steps  int
		here   byte
		ahead  byte
		behind byte
	}{
		{name: "start", src: "ab", steps: 0, here: 'a', ahead: 'b', behind: 0},
		{name: "middle", src: "abc", steps: 1, here: 'b', ahead: 'c', behind: 'a'},
		{name: "end", src: "ab", steps: 2, here: 0, ahead: 0, behind: 'b'},
		{name: "step past end is a no-op", src: "a", steps: 5, here: 0, ahead: 0, behind: 'a'},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertBytes(t, advance(test.src, test.steps), test.here, test.ahead, test.behind)
		})
	}
}

func assertPosition(
	t *testing.T,
	cur *cursor.Cursor,
	line int,
	pos int,
) {
	t.Helper()
	if cur.Line() != line || cur.Pos() != pos {
		t.Errorf("line %d pos %d, want %d %d", cur.Line(), cur.Pos(), line, pos)
	}
}

func TestLineTracking(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		steps int
		line  int
		pos   int
	}{
		{name: "first line", src: "a\nb", steps: 1, line: 1, pos: 1},
		{name: "after newline", src: "a\nb", steps: 2, line: 2, pos: 2},
		{name: "two newlines", src: "\n\nx", steps: 3, line: 3, pos: 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertPosition(t, advance(test.src, test.steps), test.line, test.pos)
		})
	}
}

func skipTerminator(cur *cursor.Cursor) {
	cur.SkipPast("*/")
}

func skipDouble(cur *cursor.Cursor) {
	cur.SkipString('"')
}

func skipSingleLiteral(cur *cursor.Cursor) {
	cur.SkipLiteral('\'')
}

func stopPoint(cur *cursor.Cursor) string {
	if cur.Done() {
		return "end"
	}
	return string([]byte{cur.Byte()})
}

func assertStopsAt(
	t *testing.T,
	cur *cursor.Cursor,
	want string,
) {
	t.Helper()
	if got := stopPoint(cur); got != want {
		t.Errorf("stopped at %q, want %q", got, want)
	}
}

func skipNested(cur *cursor.Cursor) {
	cur.SkipNested("/*", "*/")
}

func TestSkipping(t *testing.T) {
	tests := []struct {
		name string
		src  string
		move func(*cursor.Cursor)
		want string
	}{
		{name: "skip line stops at newline", src: "abc\ndef", move: (*cursor.Cursor).SkipLine, want: "\n"},
		{name: "skip line at end", src: "abc", move: (*cursor.Cursor).SkipLine, want: "end"},
		{name: "skip past terminator", src: "ab*/cd", move: skipTerminator, want: "c"},
		{name: "skip past missing terminator", src: "abcd", move: skipTerminator, want: "end"},
		{name: "nested blocks", src: "/* a /* b */ c */d", move: skipNested, want: "d"},
		{name: "unterminated nested block", src: "/* a /* b */", move: skipNested, want: "end"},
		{name: "string closes at its quote", src: `"a\"b"c`, move: skipDouble, want: "c"},
		{name: "string stops at newline", src: "\"ab\ncd", move: skipDouble, want: "\n"},
		{name: "literal runs across lines", src: "'a\nb'c", move: skipSingleLiteral, want: "c"},
		{name: "unterminated literal", src: "'ab", move: skipSingleLiteral, want: "end"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cur := cursor.New([]byte(test.src))
			test.move(cur)
			assertStopsAt(t, cur, test.want)
		})
	}
}

func TestPrefixSliceAndWidth(t *testing.T) {
	cur := cursor.New([]byte("héllo world"))
	if !cur.HasPrefix("hé") || cur.HasPrefix("x") {
		t.Error("HasPrefix wrong")
	}
	if cur.RuneWidth(1) != 2 || cur.RuneWidth(0) != 1 {
		t.Errorf("RuneWidth = %d %d, want 2 1", cur.RuneWidth(1), cur.RuneWidth(0))
	}
	cur.Skip(3)
	if got := cur.Slice(0); got != "hé" {
		t.Errorf("Slice = %q", got)
	}
}

func assertIdent(
	t *testing.T,
	src string,
	want string,
) {
	t.Helper()
	cur := cursor.New([]byte(src))
	atIdent := cur.AtIdent()
	cur.SkipIdent()
	got := fmt.Sprintf("%t|%s", atIdent, src[len(cur.Slice(0)):])
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestIdent(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "letters", src: "abc d", want: "true| d"},
		{name: "digits underscore dollar", src: "a_1$ x", want: "true| x"},
		{name: "non ascii", src: "é x", want: "true| x"},
		{name: "punctuation", src: "-a", want: "false|-a"},
		{name: "space", src: " a", want: "false| a"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertIdent(t, test.src, test.want)
		})
	}
}
