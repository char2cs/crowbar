package fs_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/view"
)

const chunkBytes = 1 << 20

type readFileCase struct {
	name string
	data []byte
}

func (tc readFileCase) run(t *testing.T) {
	files, source, _ := rootfix.NewFiles(t)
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
	files, source, _ := rootfix.NewFiles(t)
	if err := source.Write("/a.txt", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	got, err := files.Read("/a.txt", 2, 4)
	if err != nil || string(got) != "2345" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadDirListsNamesAndKinds(t *testing.T) {
	files, source, _ := rootfix.NewFiles(t)
	for _, name := range []string{"/repo/b.txt", "/repo/sub/c.txt"} {
		if err := source.Write(name, nil); err != nil {
			t.Fatal(err)
		}
	}
	got, err := files.ReadDir("/repo")
	want := []entry.Entry{{Name: "b.txt"}, {Name: "sub", Dir: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

type faultCase struct {
	name string
	call fault.CallName
	kind fault.ErrorKind
	want problem.ErrorKind
	act  func(files entry.Files) error
}

func (tc faultCase) run(t *testing.T) {
	files, _, faults := rootfix.NewFiles(t)
	faults.Inject(tc.call, fault.NewError(tc.kind, "fs grant does not reach"), 1)
	requireKind(t, tc.act(files), tc.want)
}

func readFile(files entry.Files) error {
	_, err := files.ReadFile("/x")
	return err
}

func readWindow(files entry.Files) error {
	_, err := files.Read("/x", 0, 1)
	return err
}

func readDir(files entry.Files) error {
	_, err := files.ReadDir("/x")
	return err
}

func stat(files entry.Files) error {
	_, err := files.Stat("/x")
	return err
}

func remove(files entry.Files) error {
	return files.Remove("/x")
}

func TestFaultsSurfaceAsTheMappedKind(t *testing.T) {
	cases := []faultCase{
		{"read refused", fault.CallFsRead, fault.KindDeniedRefused, problem.KindRefused, readFile},
		{"window refused", fault.CallFsRead, fault.KindDeniedRefused, problem.KindRefused, readWindow},
		{"list refused", fault.CallFsList, fault.KindDeniedRefused, problem.KindRefused, readDir},
		{"stat refused", fault.CallFsStat, fault.KindDeniedRefused, problem.KindRefused, stat},
		{"remove refused", fault.CallFsRemove, fault.KindDeniedRefused, problem.KindRefused, remove},
		{"needs approval", fault.CallFsStat, fault.KindDeniedNeedsApproval, problem.KindNeedsApproval, stat},
		{"unavailable", fault.CallFsStat, fault.KindUnavailable, problem.KindUnavailable, stat},
		{"invalid", fault.CallFsStat, fault.KindInvalid, problem.KindInvalid, stat},
		{"not found", fault.CallFsStat, fault.KindNotFound, problem.KindNotFound, stat},
		{"conflict", fault.CallFsRemove, fault.KindConflict, problem.KindConflict, remove},
		{"timeout", fault.CallFsStat, fault.KindTimeout, problem.KindTimeout, stat},
		{"cancelled", fault.CallFsStat, fault.KindCancelled, problem.KindCancelled, stat},
		{"failed", fault.CallFsRemove, fault.KindFailed, problem.KindFailed, remove},
		{"full", fault.CallFsStat, fault.KindFull, problem.KindFull, stat},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestViewsSurfaceListFailures(t *testing.T) {
	files, _, _ := rootfix.NewFiles(t)
	_, folderErr := view.Folder(files).ReadDir("/missing")
	requireKind(t, folderErr, problem.KindNotFound)
	_, ignoreErr := view.Ignore(files).ReadDir("/missing")
	requireKind(t, ignoreErr, problem.KindNotFound)
}
