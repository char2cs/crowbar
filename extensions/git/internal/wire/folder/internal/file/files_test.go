package file_test

import (
	"errors"
	"io/fs"
	"reflect"
	"testing"

	clifile "github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/file"
)

type disk struct {
	content []byte
	entries []hostfs.Entry
	failure error
}

func (d disk) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadFile(path string) (
	content []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadDir(path string) (
	entries []hostfs.Entry,
	err error,
) {
	return d.entries, d.failure
}

func (d disk) Stat(path string) (
	entry clifile.Entry,
	err error,
) {
	return clifile.Entry{}, d.failure
}

func (d disk) Remove(path string) error {
	return d.failure
}

func TestFilesReadContentAndEntries(t *testing.T) {
	files := file.NewFiles(disk{content: []byte("*.log\n"), entries: []hostfs.Entry{{Name: "a"}, {Name: "d", Dir: true}}})
	content, err := files.ReadFile("/r/.gitignore")
	if err != nil || string(content) != "*.log\n" {
		t.Fatalf("content = %q err = %v", content, err)
	}
	entries, err := files.ReadDir("/r")
	want := []repo.Entry{{Name: "a"}, {Name: "d", Dir: true}}
	if err != nil || !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %+v err = %v, want %+v", entries, err, want)
	}
}

type missingCase struct {
	name    string
	failure error
	missing bool
}

func (tc missingCase) run(t *testing.T) {
	files := file.NewFiles(disk{failure: tc.failure})
	_, fileErr := files.ReadFile("/r/.gitignore")
	_, dirErr := files.ReadDir("/r")
	for _, err := range []error{fileErr, dirErr} {
		if errors.Is(err, fs.ErrNotExist) != tc.missing || !errors.Is(err, tc.failure) {
			t.Fatalf("err = %v, missing want %v", err, tc.missing)
		}
	}
}

func TestFilesReportMissingPathsAsNotExisting(t *testing.T) {
	cases := []missingCase{
		{"not found", denied(guest.KindNotFound), true},
		{"denied", denied(guest.KindNeedsApproval), false},
		{"other", errors.New("boom"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func denied(kind guest.ErrorKind) error {
	return guest.Error{Kind: kind, Message: "no"}
}
