package mark_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
)

type boardCase struct {
	name    string
	room    int
	entries []mark.Entry
	want    []string
	ignored []string
}

func boardOf(
	room int,
	entries []mark.Entry,
) (board *mark.Board) {
	board = mark.NewBoard(room)
	for _, entry := range entries {
		board.Add(entry)
	}
	return board
}

func shown(marks []mark.Mark) (texts []string) {
	for _, one := range marks {
		text := one.Path + " " + *one.Badge().Text
		if one.Conflicted {
			text += " conflict"
		}
		texts = append(texts, text)
	}
	return texts
}

func (tc boardCase) run(t *testing.T) {
	board := boardOf(tc.room, tc.entries)
	if got := shown(board.Marks()); !slices.Equal(got, tc.want) {
		t.Fatalf("marks = %q, want %q", got, tc.want)
	}
	if got := shown(board.Ignored()); !slices.Equal(got, tc.ignored) {
		t.Fatalf("ignored = %q, want %q", got, tc.ignored)
	}
}

func TestABoardShowsFilesAndTheirFolders(t *testing.T) {
	cases := []boardCase{
		{
			name: "the strongest mark reaches the folders",
			room: 9,
			entries: []mark.Entry{
				{Path: "a/b/new.go", Kind: mark.KindUntracked},
				{Path: "a/b/gone.go", Kind: mark.KindDeleted},
				{Path: "a/skip.go", Kind: mark.KindIgnored},
				{Path: "top.go", Kind: mark.KindModified},
			},
			want:    []string{"a D", "a/b D", "a/b/gone.go D", "a/b/new.go U", "top.go M"},
			ignored: []string{"a/skip.go !"},
		},
		{
			name:    "a folder git reports keeps its own mark",
			room:    9,
			entries: []mark.Entry{{Path: "a", Kind: mark.KindAdded}, {Path: "a/f.go", Kind: mark.KindDeleted}},
			want:    []string{"a A", "a/f.go D"},
		},
		{
			name:    "a folder git reports after its files keeps its own mark",
			room:    9,
			entries: []mark.Entry{{Path: "a/f.go", Kind: mark.KindDeleted}, {Path: "a/", Kind: mark.KindUntracked}},
			want:    []string{"a U", "a/f.go D"},
		},
		{
			name: "a folder is a conflict until something stronger is in it",
			room: 9,
			entries: []mark.Entry{
				{Path: "a/x", Kind: mark.KindModified, Conflicted: true},
				{Path: "b/x", Kind: mark.KindModified, Conflicted: true},
				{Path: "b/y", Kind: mark.KindDeleted},
			},
			want: []string{"a M conflict", "a/x M conflict", "b/x M conflict", "b D", "b/y D"},
		},
		{
			name:    "the first names stay when there is no room for all",
			room:    2,
			entries: []mark.Entry{{Path: "c", Kind: mark.KindModified}, {Path: "a", Kind: mark.KindModified}, {Path: "b", Kind: mark.KindModified}},
			want:    []string{"a M", "b M"},
		},
		{
			name: "conflicts stay when there is no room for all",
			room: 2,
			entries: []mark.Entry{
				{Path: "a", Kind: mark.KindModified},
				{Path: "b", Kind: mark.KindModified},
				{Path: "z", Kind: mark.KindModified, Conflicted: true},
			},
			want: []string{"z M conflict", "a M"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
