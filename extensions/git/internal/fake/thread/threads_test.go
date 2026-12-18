package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

func newThreads(t *testing.T) (
	*thread.Threads,
	*folder.Folders,
) {
	t.Helper()
	folders := expect.Folders(t)
	return thread.NewThreads(fault.NewFaults(), folders), folders
}

func createIn(
	t *testing.T,
	threads *thread.Threads,
	folder string,
) string {
	t.Helper()
	id, err := threads.Create(thread.ThreadSpec{SpaceID: "s1", Folder: folder})
	expect.NoError(t, err)
	return id
}

func TestThreadsCreateAndGet(t *testing.T) {
	threads, folders := newThreads(t)
	folder, err := folders.Upsert(expect.RepoSpec("s1", "wt:/a"), nil)
	expect.NoError(t, err)
	prompt, provider := "fix the bug", "claude"
	id, err := threads.Create(thread.ThreadSpec{SpaceID: "s1", Folder: "wt:/a", Prompt: &prompt, Provider: &provider})
	expect.NoError(t, err)
	expect.Equal(t, id, "thread-1")
	info, err := threads.Get(id)
	expect.NoError(t, err)
	expect.Equal(t, info, thread.ThreadInfo{ID: id, SpaceID: "s1", FolderID: &folder.ID, Title: prompt, Provider: provider, State: "pending"})
}

func TestThreadsListByFolder(t *testing.T) {
	threads, _ := newThreads(t)
	for _, folder := range []string{"a", "b", "a"} {
		createIn(t, threads, folder)
	}
	listed, err := threads.List("a")
	expect.NoError(t, err)
	var ids []string
	for _, info := range listed {
		ids = append(ids, info.ID)
	}
	expect.Equal(t, ids, []string{"thread-1", "thread-3"})
}

func TestThreadsMove(t *testing.T) {
	threads, _ := newThreads(t)
	id := createIn(t, threads, "a")
	prepare := "git.prepare"
	expect.NoError(t, threads.Move(id, "b", &prepare, nil))
	inA, _ := threads.List("a")
	inB, _ := threads.List("b")
	expect.Equal(t, len(inA), 0)
	expect.Equal(t, len(inB), 1)
	expect.Equal(t, threads.Moves(), []thread.ThreadMove{{ID: id, Folder: "b", Prepare: &prepare}})
}

func TestThreadsPostAndDelete(t *testing.T) {
	threads, _ := newThreads(t)
	id := createIn(t, threads, "a")
	expect.NoError(t, threads.Post(id, "hello"))
	expect.Equal(t, threads.Posts(), []thread.ThreadPost{{ID: id, Text: "hello"}})
	expect.NoError(t, threads.Delete(id))
	_, err := threads.Get(id)
	expect.Kind(t, err, fault.KindNotFound)
	expect.Equal(t, createIn(t, threads, "a") == id, false)
}

func TestThreadsUnknownIDIsNotFound(t *testing.T) {
	threads, _ := newThreads(t)
	_, get := threads.Get("nope")
	cases := map[string]error{
		"get":    get,
		"move":   threads.Move("nope", "a", nil, nil),
		"post":   threads.Post("nope", "x"),
		"delete": threads.Delete("nope"),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			expect.Kind(t, err, fault.KindNotFound)
		})
	}
}

func TestThreadsSeedKeepsGivenState(t *testing.T) {
	threads, _ := newThreads(t)
	turn := turn.TurnInfo{ID: "turn-1", Status: "running"}
	threads.Seed(thread.ThreadInfo{ID: "t9", SpaceID: "s1", State: "running", LastTurn: &turn}, "a")
	info, err := threads.Get("t9")
	expect.NoError(t, err)
	expect.Equal(t, info.State, "running")
	expect.Equal(t, info.LastTurn.ID, "turn-1")
}

func TestThreadsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	threads := thread.NewThreads(faults, folder.NewFolders(faults, t.TempDir()))
	faults.Inject(fault.CallThreadsCreate, fault.NewError(fault.KindFull, "quota"), 1)
	_, err := threads.Create(thread.ThreadSpec{})
	expect.Kind(t, err, fault.KindFull)
	_, err = threads.Create(thread.ThreadSpec{})
	expect.NoError(t, err)
}
