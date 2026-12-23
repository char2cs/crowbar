package fs_test

import (
	"bytes"
	"slices"
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"

	fsfake "github.com/char2cs/crowbar/extensions/git/tests/fake/fs"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

const chunkBytes = 1 << 20

type readFileCase struct {
	name string
	data []byte
}

func (tc readFileCase) run(t *testing.T) {
	files, source, _ := fsfake.NewFiles()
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
	files, source, _ := fsfake.NewFiles()
	if err := source.Write("/a.txt", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	got, err := files.Read("/a.txt", 2, 4)
	if err != nil || string(got) != "2345" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadDirListsNamesAndKinds(t *testing.T) {
	files, source, _ := fsfake.NewFiles()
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
	files, _, faults := fsfake.NewFiles()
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
	files, _, _ := fsfake.NewFiles()
	_, folderErr := view.Folder(files).ReadDir("/missing")
	requireKind(t, folderErr, problem.KindNotFound)
	_, ignoreErr := view.Ignore(files).ReadDir("/missing")
	requireKind(t, ignoreErr, problem.KindNotFound)
}

func TestPortReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	files := fs.New(fs.Imports{
		Release: freed.release,
		Read: func(
			string,
			uint64,
			uint32,
		) cm.Result[witfs.ErrorShape, cm.List[uint8], types.Error] {
			return cm.OK[cm.Result[witfs.ErrorShape, cm.List[uint8], types.Error]](cm.ToList([]byte("content")))
		},
		List: func(string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], types.Error] {
			listed := []witfs.Entry{{Name: handed("one")}, {Name: handed("two"), Dir: true}}
			return cm.OK[cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], types.Error]](cm.ToList(listed))
		},
		Stat: func(string) cm.Result[witfs.EntryShape, witfs.Entry, types.Error] {
			return cm.OK[cm.Result[witfs.EntryShape, witfs.Entry, types.Error]](witfs.Entry{Name: handed("six")})
		},
	})
	if _, err := files.ReadFile("/r/a"); err != nil {
		t.Fatal(err)
	}
	freed.requireOnce(t, 1)
	if _, err := files.ReadDir("/r"); err != nil {
		t.Fatal(err)
	}
	freed.requireOnce(t, 4)
	if _, err := files.Stat("/r/a"); err != nil {
		t.Fatal(err)
	}
	freed.requireOnce(t, 5)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
