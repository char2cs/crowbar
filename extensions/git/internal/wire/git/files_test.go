package git_test

import (
	"testing"

	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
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
