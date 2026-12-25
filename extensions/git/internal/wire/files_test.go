package wire_test

import (
	"io/fs"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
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
	found, err := files.Stat("/repo/.git/index.lock")
	if err != nil || found.ModifiedMs != uint64(w.host.Clock.Now().UnixMilli()) {
		t.Fatalf("entry = %+v err=%v", found, err)
	}
	if _, err := files.Stat("/repo/none"); err == nil {
		t.Fatal("stat of a missing path succeeded")
	}
}

type grantedFiles struct {
	entry.Files
	found  port.Entry
	failed error
}

func (g grantedFiles) Stat(string) (
	found port.Entry,
	err error,
) {
	return g.found, g.failed
}

func (grantedFiles) ReadDir(string) (
	entries []entry.Entry,
	err error,
) {
	return nil, problem.Refused("the parent of an allocated folder is outside the allowed roots")
}

type linkedCase struct {
	name   string
	files  grantedFiles
	want   bool
	failed bool
}

func (tc linkedCase) run(t *testing.T) {
	got, err := wire.NewFiles(tc.files).Linked("/crowbar/git/mine")
	wrong := got != tc.want || (err != nil) != tc.failed
	if wrong {
		t.Fatalf("linked = %v, err = %v", got, err)
	}
}

func TestFilesSayWhenSomethingElseStandsWhereADirectoryWas(t *testing.T) {
	cases := []linkedCase{
		{name: "directory", files: grantedFiles{found: port.Entry{Dir: true}}},
		{name: "not a directory", want: true},
		{name: "nothing there", files: grantedFiles{failed: fs.ErrNotExist}},
		{name: "refused", files: grantedFiles{failed: problem.Refused("outside")}, failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
