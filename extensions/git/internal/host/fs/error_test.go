package fs_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type faultCase struct {
	name string
	call fake.CallName
	kind fake.ErrorKind
	want guest.ErrorKind
	act  func(files fs.Files) error
}

func (tc faultCase) run(t *testing.T) {
	files, _, faults := newFiles(t)
	faults.Inject(tc.call, fake.NewError(tc.kind, "fs grant does not reach"), 1)
	requireKind(t, tc.act(files), tc.want)
}

func readFile(files fs.Files) error {
	_, err := files.ReadFile("/x")
	return err
}

func readWindow(files fs.Files) error {
	_, err := files.Read("/x", 0, 1)
	return err
}

func readDir(files fs.Files) error {
	_, err := files.ReadDir("/x")
	return err
}

func stat(files fs.Files) error {
	_, err := files.Stat("/x")
	return err
}

func remove(files fs.Files) error {
	return files.Remove("/x")
}

func TestFaultsSurfaceAsTheMappedKind(t *testing.T) {
	cases := []faultCase{
		{"read refused", fake.CallFsRead, fake.KindDeniedRefused, guest.KindRefused, readFile},
		{"window refused", fake.CallFsRead, fake.KindDeniedRefused, guest.KindRefused, readWindow},
		{"list refused", fake.CallFsList, fake.KindDeniedRefused, guest.KindRefused, readDir},
		{"stat refused", fake.CallFsStat, fake.KindDeniedRefused, guest.KindRefused, stat},
		{"remove refused", fake.CallFsRemove, fake.KindDeniedRefused, guest.KindRefused, remove},
		{"needs approval", fake.CallFsStat, fake.KindDeniedNeedsApproval, guest.KindNeedsApproval, stat},
		{"unavailable", fake.CallFsStat, fake.KindUnavailable, guest.KindUnavailable, stat},
		{"invalid", fake.CallFsStat, fake.KindInvalid, guest.KindInvalid, stat},
		{"not found", fake.CallFsStat, fake.KindNotFound, guest.KindNotFound, stat},
		{"conflict", fake.CallFsRemove, fake.KindConflict, guest.KindConflict, remove},
		{"timeout", fake.CallFsStat, fake.KindTimeout, guest.KindTimeout, stat},
		{"cancelled", fake.CallFsStat, fake.KindCancelled, guest.KindCancelled, stat},
		{"failed", fake.CallFsRemove, fake.KindFailed, guest.KindFailed, remove},
		{"full", fake.CallFsStat, fake.KindFull, guest.KindFull, stat},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
