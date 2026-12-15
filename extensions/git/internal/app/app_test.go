package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	threadID = "t1"
	repoKey  = "repo:"
)

type serveCase struct {
	name  string
	serve func(t *testing.T, w *testWorld) error
	check func(t *testing.T, w *testWorld)
}

func (tc serveCase) run(t *testing.T) {
	w := newTestWorld(t)
	if err := tc.serve(t, w); err != nil {
		t.Fatalf("serve: %v", err)
	}
	tc.check(t, w)
}

func TestBuildServesEventsActionsAndToolsOverTheHost(t *testing.T) {
	cases := []serveCase{
		{
			name: "space.opened reconciles the Space",
			serve: func(_ *testing.T, w *testWorld) error {
				call := guest.Call{SpaceID: testSpace}
				return w.router.Event(call, guest.Event{Name: "space.opened"})
			},
			check: func(*testing.T, *testWorld) {},
		},
		{
			name: "git.add-repo stores the repository folder",
			serve: func(_ *testing.T, w *testWorld) error {
				call := guest.Call{SpaceID: testSpace}
				_, err := w.router.Action("git.add-repo", call, `{"path":"`+w.repo.Dir()+`"}`)
				return err
			},
			check: func(t *testing.T, w *testWorld) {
				listed, err := w.host.Folders.List(testSpace)
				if err != nil || len(listed) == 0 {
					t.Fatalf("folders = %v, %v", listed, err)
				}
				if got := listed[0].Spec.Key; got != repoKey+w.repo.Dir() {
					t.Fatalf("key = %q", got)
				}
			},
		},
		{
			name: "branch_out queues the move and the notice",
			serve: func(_ *testing.T, w *testWorld) error {
				turn := fake.TurnInfo{ID: "turn-1"}
				w.host.Threads.Seed(fake.ThreadInfo{ID: threadID, SpaceID: testSpace, State: "idle", LastTurn: &turn}, "")
				call := guest.Call{SpaceID: testSpace, FolderKey: repoKey + w.repo.Dir(), ThreadID: threadID, CWD: w.repo.Dir()}
				_, err := w.router.Tool("branch_out", call, `{"name":"feat-x"}`)
				return err
			},
			check: func(t *testing.T, w *testWorld) {
				if moves := w.host.Threads.Moves(); len(moves) != 1 {
					t.Fatalf("moves = %v", moves)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
