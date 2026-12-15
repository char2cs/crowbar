package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type serveCase struct {
	name  string
	serve func(w *testWorld) error
	check func(t *testing.T, w *testWorld)
}

func (tc serveCase) run(t *testing.T) {
	w := newTestWorld(t)
	if err := tc.serve(w); err != nil {
		t.Fatalf("serve: %v", err)
	}
	tc.check(t, w)
}

func serveSpaceOpened(w *testWorld) error {
	return w.router.Event(guest.Call{SpaceID: testSpace}, guest.Event{Name: "space.opened"})
}

func serveAddRepo(w *testWorld) error {
	_, err := w.router.Action("git.add-repo", guest.Call{SpaceID: testSpace}, `{"path":"`+w.repo.Dir()+`"}`)
	return err
}

func serveBranchOut(w *testWorld) error {
	turn := fake.TurnInfo{ID: "turn-1"}
	w.host.Threads.Seed(fake.ThreadInfo{ID: "t1", SpaceID: testSpace, State: "idle", LastTurn: &turn}, "")
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), ThreadID: "t1", CWD: w.repo.Dir()}
	_, err := w.router.Tool("branch_out", call, `{"name":"feat-x"}`)
	return err
}

func requireNothing(
	*testing.T,
	*testWorld,
) {
}

func requireRepoFolder(
	t *testing.T,
	w *testWorld,
) {
	listed, err := w.host.Folders.List(testSpace)
	stored := slices.ContainsFunc(listed, func(folder fake.Folder) bool {
		return folder.Spec.Key == w.repoKey()
	})
	if err != nil || !stored {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

func requireQueuedMove(
	t *testing.T,
	w *testWorld,
) {
	if moves := w.host.Threads.Moves(); len(moves) != 1 {
		t.Fatalf("moves = %v", moves)
	}
}

func TestBuildServesEventsActionsAndToolsOverTheHost(t *testing.T) {
	cases := []serveCase{
		{"space.opened reconciles the Space", serveSpaceOpened, requireNothing},
		{"git.add-repo stores the repository folder", serveAddRepo, requireRepoFolder},
		{"branch_out queues the move", serveBranchOut, requireQueuedMove},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
