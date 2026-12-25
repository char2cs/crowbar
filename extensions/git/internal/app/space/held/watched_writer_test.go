package held_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space/held"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

type storedFolders struct {
	countedFolders
	folders []spec.Folder
}

func (s *storedFolders) List(string) (
	folders []spec.Folder,
	err error,
) {
	return s.folders, nil
}

func (s *storedFolders) Upsert(
	written spec.Spec,
	_ *uint64,
) (
	folder spec.Folder,
	err error,
) {
	folder = spec.Folder{Spec: written}
	s.folders = append(s.folders, folder)
	return folder, nil
}

func (*storedFolders) Remove(
	string,
	string,
) error {
	return nil
}

func (*storedFolders) PutIcon([]byte) (
	reference string,
	err error,
) {
	return "", nil
}

type gitRunner struct{}

func (gitRunner) Run(request port.Request) (
	result port.Result,
	err error,
) {
	command := exec.CommandContext(context.Background(), "git", request.Args...)
	command.Dir = request.Cwd
	out, err := command.Output()
	return port.Result{Stdout: string(out)}, err
}

type quiet struct{}

func (quiet) Warn(string) {}

func git(
	t *testing.T,
	dir string,
	args ...string,
) {
	t.Helper()
	_, err := gitRunner{}.Run(port.Request{Cwd: dir, Args: args})
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
}

func TestAFolderWrittenInTheCallIsKnownToItUnderALink(t *testing.T) {
	disk, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "link")
	if err = os.Symlink(disk, root); err != nil {
		t.Fatal(err)
	}
	repo, side := filepath.Join(root, "app"), filepath.Join(root, "side")
	if err = os.Mkdir(filepath.Join(disk, "app"), 0o700); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "first")
	source := &storedFolders{}
	folders := held.New(source)
	call := func() invocation.Call { return invocation.Call{SpaceID: "s1"} }
	owned := wire.NewOwnership(call, space.NewOwnedWorktrees(source, folders))
	service := worktree.New(gitRunner{}, quiet{}, func() []string { return []string{root} }, owned, fake.DiskPaths{})
	git(t, repo, "worktree", "add", "-q", "-b", "side", side)
	if _, err = service.List(repo); err != nil {
		t.Fatal(err)
	}

	written := spec.Spec{SpaceID: "s1", Key: "repo:" + repo + "/wt:" + side, Path: &side}
	if _, err = folders.WatchWriter(source).Upsert(written, nil); err != nil {
		t.Fatal(err)
	}
	holder, err := service.ResolveHolder(repo, "side")

	want := checkout.Holder{Kind: checkout.HeldByManaged, Path: side}
	if err != nil || holder != want {
		t.Fatalf("holder = %+v, %v", holder, err)
	}
}

func upsert(
	folders *held.Folders,
	source *storedFolders,
) error {
	_, err := folders.WatchWriter(source).Upsert(spec.Spec{SpaceID: "s1"}, nil)
	return err
}

func remove(
	folders *held.Folders,
	source *storedFolders,
) error {
	return folders.WatchWriter(source).Remove("s1", "k")
}

type writeCase struct {
	name  string
	write func(
		folders *held.Folders,
		source *storedFolders,
	) error
	moves int
}

func (tc writeCase) run(t *testing.T) {
	source := &storedFolders{}
	folders := held.New(source)
	moved := 0
	folders.OnMove(func() { moved++ })
	list(t, folders)
	source.folders = []spec.Folder{{}}

	err := tc.write(folders, source)

	listed, listErr := folders.List("s1")
	failed := err != nil || listErr != nil
	dropped := len(listed) > 0
	wrong := !dropped || moved != tc.moves
	if failed || wrong {
		t.Fatalf("listed %d, moved %d: %v %v", len(listed), moved, err, listErr)
	}
}

func TestAFolderCreatedOrRemovedDropsTheHeldListingAndMovesPlaces(t *testing.T) {
	cases := []writeCase{
		{name: "upsert", write: upsert, moves: 1},
		{name: "remove", write: remove, moves: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
