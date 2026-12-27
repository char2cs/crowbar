package part_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/part"
)

const long = 10_000

type step func(cutter *part.Cutter)

func header(count int) step {
	return func(cutter *part.Cutter) {
		for range count {
			cutter.Header()
		}
	}
}

func hunk(
	oldStart int,
	newStart int,
) step {
	return func(cutter *part.Cutter) { cutter.Hunk(oldStart, newStart) }
}

func rows(
	kind byte,
	count int,
) step {
	return wideRows(kind, count, 1)
}

func wideRows(
	kind byte,
	count int,
	size int,
) step {
	return func(cutter *part.Cutter) {
		for range count {
			cutter.Row(kind, size)
		}
	}
}

type cutterCase struct {
	name  string
	steps []step
	want  []part.Part
}

func (tc cutterCase) run(t *testing.T) {
	cutter := &part.Cutter{}
	for _, take := range tc.steps {
		take(cutter)
	}
	if got := cutter.Parts(); !slices.Equal(got, tc.want) {
		t.Fatalf("parts = %+v, want %+v", got, tc.want)
	}
}

func TestALongFileIsCutWhereEveryPartCanBeReadAlone(t *testing.T) {
	cases := []cutterCase{
		{name: "nothing"},
		{name: "as long as one part", steps: []step{header(4), hunk(0, 1), rows('+', long)}},
		{
			name:  "one hunk longer than a part",
			steps: []step{header(4), hunk(0, 1), rows('+', 2*long+5)},
			want: []part.Part{
				{Offset: 0, Lines: long + 5, OldStart: 0, NewStart: 1, Added: long},
				{Offset: long + 5, Lines: long, OldStart: 0, NewStart: long + 1, Added: long},
				{Offset: 2*long + 5, Lines: 5, OldStart: 0, NewStart: 2*long + 1, Added: 5},
			},
		},
		{
			name:  "the next hunk starts the next part",
			steps: []step{header(4), hunk(1, 1), rows('-', long), hunk(20_000, 9_000), rows(' ', 3), rows('+', 1)},
			want: []part.Part{
				{Offset: 0, Lines: long + 5, OldStart: 1, NewStart: 1, Removed: long},
				{Offset: long + 5, Lines: 5, OldStart: 20_000, NewStart: 9_000, Context: 3, Added: 1},
			},
		},
		{
			name:  "a part never ends in a hunk that shows no change yet",
			steps: []step{header(4), hunk(1, 1), rows('+', long-1), hunk(50, 20_000), rows(' ', 3), rows('+', 2)},
			want: []part.Part{
				{Offset: 0, Lines: long + 9, OldStart: 1, NewStart: 1, Context: 3, Added: long},
				{Offset: long + 9, Lines: 1, OldStart: 53, NewStart: 20_004, Added: 1},
			},
		},
		{
			name:  "the note about a missing line end stays with its line",
			steps: []step{header(4), hunk(1, 1), rows('-', long), rows('\\', 1), rows('+', 1), rows('\\', 1)},
			want: []part.Part{
				{Offset: 0, Lines: long + 6, OldStart: 1, NewStart: 1, Removed: long},
				{Offset: long + 6, Lines: 2, OldStart: long + 1, NewStart: 1, Added: 1},
			},
		},
		{
			name:  "as many bytes as a part carries",
			steps: []step{header(4), hunk(0, 1), wideRows('+', 20, 64<<10)},
			want: []part.Part{
				{Offset: 0, Lines: 21, OldStart: 0, NewStart: 1, Added: 16},
				{Offset: 21, Lines: 4, OldStart: 0, NewStart: 17, Added: 4},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
