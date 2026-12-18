package app_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type workingCase struct {
	name  string
	fault *fake.Error
	want  string
}

func (tc workingCase) run(t *testing.T) {
	w := newTestWorld(t)
	w.seedRepo(t)
	w.repo.Write("scratch.txt", "from disk\n")
	if err := w.host.Fs.Write(filepath.Join(w.repo.Dir(), "scratch.txt"), []byte("from fs")); err != nil {
		t.Fatalf("mirror file: %v", err)
	}
	if tc.fault != nil {
		w.host.Faults.Inject(fake.CallFsRead, *tc.fault, 1)
	}
	call := invocation.Call{SpaceID: testSpace, FolderKey: w.repoKey(), CWD: w.repo.Dir()}
	result, err := w.router.Action("git.diff", call, `{"view":"sides","path":"scratch.txt"}`)
	if err != nil {
		t.Fatalf("sides: %v", err)
	}
	if got := newSide(t, result.Value); got != tc.want {
		t.Fatalf("sides = %s, want new %q", result.Value, tc.want)
	}
}

func newSide(
	t *testing.T,
	value string,
) string {
	var texts struct {
		New *string `json:"new"`
	}
	if err := codec.DecodeJSON([]byte(value), &texts); err != nil || texts.New == nil {
		t.Fatalf("sides = %s: %v", value, err)
	}
	return *texts.New
}

func TestWorkingSideFallsBackToGitWhenTheFsGrantDoesNotReach(t *testing.T) {
	cases := []workingCase{
		{"the fs grant reaches the file", nil, "from fs"},
		{"the fs refuses the read", faultOf(fake.KindDeniedRefused), "from disk\n"},
		{"the fs needs approval", faultOf(fake.KindDeniedNeedsApproval), "from disk\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func faultOf(kind fake.ErrorKind) *fake.Error {
	failure := fake.NewError(kind, "no grant")
	return &failure
}
