package fs_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

const chunkBytes = 1 << 20

type readFileCase struct {
	name string
	data []byte
}

func (tc readFileCase) run(t *testing.T) {
	files, source, _ := newFiles(t)
	if err := source.Write("/repo/.gitignore", tc.data); err != nil {
		t.Fatal(err)
	}
	got, err := files.ReadFile("/repo/.gitignore")
	if err != nil || !bytes.Equal(got, tc.data) {
		t.Fatalf("got %d bytes, %v; want %d", len(got), err, len(tc.data))
	}
}

func TestReadFileReturnsTheWholeContent(t *testing.T) {
	cases := []readFileCase{
		{"empty", nil},
		{"short", []byte("*.log\n")},
		{"multiple chunks", bytes.Repeat([]byte("x"), 2*chunkBytes+5)},
		{"exactly one chunk", bytes.Repeat([]byte("y"), chunkBytes)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReadReturnsTheRequestedWindow(t *testing.T) {
	files, source, _ := newFiles(t)
	if err := source.Write("/a.txt", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	got, err := files.Read("/a.txt", 2, 4)
	if err != nil || string(got) != "2345" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadDirListsNamesAndKinds(t *testing.T) {
	files, source, _ := newFiles(t)
	for _, name := range []string{"/repo/b.txt", "/repo/sub/c.txt"} {
		if err := source.Write(name, nil); err != nil {
			t.Fatal(err)
		}
	}
	got, err := files.ReadDir("/repo")
	want := []fs.Entry{{Name: "b.txt"}, {Name: "sub", Dir: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}
