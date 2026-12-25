package wire_test

import (
	"testing"

	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

func TestFilesSatisfyTheSideAndMergeDependencies(t *testing.T) {
	var (
		files              = wire.NewFiles(newWorld(fake.NewRepo(t)).files)
		_     source.Files = files
		_     dep.Files    = files
	)
}

type readCase struct {
	name   string
	path   string
	offset uint64
	length uint32
	want   string
	failed bool
}

func (tc readCase) run(files *wire.Files) func(t *testing.T) {
	return func(t *testing.T) {
		got, err := files.Read(tc.path, tc.offset, tc.length)
		if (err != nil) != tc.failed || string(got) != tc.want {
			t.Fatalf("got %q err=%v, want %q failed=%v", got, err, tc.want, tc.failed)
		}
	}
}

func TestFilesReadAWindowOfAFile(t *testing.T) {
	w := newWorld(fake.NewRepo(t))
	if err := w.host.Fs.Write("/repo/a.txt", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	cases := []readCase{
		{name: "window", path: "/repo/a.txt", offset: 2, length: 4, want: "2345"},
		{name: "whole", path: "/repo/a.txt", length: 100, want: "0123456789"},
		{name: "missing", path: "/repo/none", length: 1, failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(wire.NewFiles(w.files)))
	}
}

func TestFilesStatReportsModification(t *testing.T) {
	w := newWorld(fake.NewRepo(t))
	if err := w.host.Fs.Write("/repo/.git/index.lock", nil); err != nil {
		t.Fatal(err)
	}
	files := wire.NewFiles(w.files)
	entry, err := files.Stat("/repo/.git/index.lock")
	if err != nil || entry.ModifiedMs != uint64(w.host.Clock.Now().UnixMilli()) {
		t.Fatalf("entry = %+v err=%v", entry, err)
	}
	if _, err := files.Stat("/repo/none"); err == nil {
		t.Fatal("stat of a missing path succeeded")
	}
}

type linkedCase struct {
	name string
	path string
	want bool
}

func (tc linkedCase) run(files *wire.Files) func(t *testing.T) {
	return func(t *testing.T) {
		got, err := files.Linked(tc.path)
		if err != nil || got != tc.want {
			t.Fatalf("linked = %v, err = %v", got, err)
		}
	}
}

func TestFilesSayWhenSomethingElseStandsWhereADirectoryWas(t *testing.T) {
	w := newWorld(fake.NewRepo(t))
	if err := w.host.Fs.Write("/repo/sub/file", nil); err != nil {
		t.Fatal(err)
	}
	cases := []linkedCase{
		{name: "directory", path: "/repo/sub"},
		{name: "not a directory", path: "/repo/sub/file", want: true},
		{name: "nothing there", path: "/repo/sub/none"},
		{name: "no parent", path: "/none/none"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(wire.NewFiles(w.files)))
	}
}
