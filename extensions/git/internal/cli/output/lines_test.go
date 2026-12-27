package output_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

type linesCase struct {
	name   string
	chunks []string
	want   []string
}

func (tc linesCase) run(t *testing.T) {
	var got []string
	lines := output.NewLines(5, func(line []byte) error {
		got = append(got, string(line))
		return nil
	})
	for _, chunk := range tc.chunks {
		if taken, err := lines.Write([]byte(chunk)); err != nil || taken != len(chunk) {
			t.Fatalf("Write(%q) = %d, %v", chunk, taken, err)
		}
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("lines = %q, want %q", got, tc.want)
	}
}

func TestLinesAreWholeWhereverTheOutputIsSplit(t *testing.T) {
	cases := []linesCase{
		{name: "nothing"},
		{name: "one chunk", chunks: []string{"a\n\nb\n"}, want: []string{"a", "", "b"}},
		{name: "a line over three chunks", chunks: []string{"a", "b", "c\nd\n"}, want: []string{"abc", "d"}},
		{name: "a break at the end of a chunk", chunks: []string{"ab", "\n", "c\n"}, want: []string{"ab", "c"}},
		{name: "only the start of a long line is kept", chunks: []string{"abcdefgh\nabc", "defgh", "ij\nk\n"}, want: []string{"abcde", "abcde", "k"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestLinesStopWhereTheReaderHasEnough(t *testing.T) {
	seen := 0
	lines := output.NewLines(5, func([]byte) error {
		seen++
		return output.ErrEnough
	})

	_, err := lines.Write([]byte("a\nb\n"))

	if !errors.Is(err, output.ErrEnough) || seen != 1 {
		t.Fatalf("err = %v after %d lines", err, seen)
	}
}

func TestRecordsEndAtAZeroByte(t *testing.T) {
	var got []string
	records := output.NewRecords(5, func(record []byte) error {
		got = append(got, string(record))
		return nil
	})

	for _, chunk := range []string{"a\nb\x00c", "d\x00\x00abcdefg\x00"} {
		if _, err := records.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}

	if want := []string{"a\nb", "cd", "", "abcde"}; !slices.Equal(got, want) {
		t.Fatalf("records = %q, want %q", got, want)
	}
}
