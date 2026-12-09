package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func newThreads(t *testing.T) (
	*fake.Threads,
	*fake.Folders,
) {
	t.Helper()
	folders := newFolders(t)
	return fake.NewThreads(fake.NewFaults(), folders), folders
}

func createIn(
	t *testing.T,
	threads *fake.Threads,
	folder string,
) string {
	t.Helper()
	id, err := threads.Create(fake.ThreadSpec{SpaceID: "s1", Folder: folder})
	requireNoError(t, err)
	return id
}

func TestThreadsCreateAndGet(t *testing.T) {
	threads, folders := newThreads(t)
	folder, err := folders.Upsert(repoSpec("s1", "wt:/a"), nil)
	requireNoError(t, err)
	prompt, provider := "fix the bug", "claude"
	id, err := threads.Create(fake.ThreadSpec{SpaceID: "s1", Folder: "wt:/a", Prompt: &prompt, Provider: &provider})
	requireNoError(t, err)
	requireEqual(t, id, "thread-1")
	info, err := threads.Get(id)
	requireNoError(t, err)
	requireEqual(t, info, fake.ThreadInfo{ID: id, SpaceID: "s1", FolderID: &folder.ID, Title: prompt, Provider: provider, State: "pending"})
}

func TestThreadsListByFolder(t *testing.T) {
	threads, _ := newThreads(t)
	for _, folder := range []string{"a", "b", "a"} {
		createIn(t, threads, folder)
	}
	listed, err := threads.List("a")
	requireNoError(t, err)
	var ids []string
	for _, info := range listed {
		ids = append(ids, info.ID)
	}
	requireEqual(t, ids, []string{"thread-1", "thread-3"})
}

func TestThreadsMove(t *testing.T) {
	threads, _ := newThreads(t)
	id := createIn(t, threads, "a")
	prepare := "git.prepare"
	requireNoError(t, threads.Move(id, "b", &prepare, nil))
	inA, _ := threads.List("a")
	inB, _ := threads.List("b")
	requireEqual(t, len(inA), 0)
	requireEqual(t, len(inB), 1)
	requireEqual(t, threads.Moves(), []fake.ThreadMove{{ID: id, Folder: "b", Prepare: &prepare}})
}

func TestThreadsPostAndDelete(t *testing.T) {
	threads, _ := newThreads(t)
	id := createIn(t, threads, "a")
	requireNoError(t, threads.Post(id, "hello"))
	requireEqual(t, threads.Posts(), []fake.ThreadPost{{ID: id, Text: "hello"}})
	requireNoError(t, threads.Delete(id))
	_, err := threads.Get(id)
	requireKind(t, err, fake.KindNotFound)
	requireEqual(t, createIn(t, threads, "a") == id, false)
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
			requireKind(t, err, fake.KindNotFound)
		})
	}
}

func TestThreadsSeedKeepsGivenState(t *testing.T) {
	threads, _ := newThreads(t)
	turn := fake.TurnInfo{ID: "turn-1", Status: "running"}
	threads.Seed(fake.ThreadInfo{ID: "t9", SpaceID: "s1", State: "running", LastTurn: &turn}, "a")
	info, err := threads.Get("t9")
	requireNoError(t, err)
	requireEqual(t, info.State, "running")
	requireEqual(t, info.LastTurn.ID, "turn-1")
}

func TestThreadsInjectedFaults(t *testing.T) {
	faults := fake.NewFaults()
	threads := fake.NewThreads(faults, fake.NewFolders(faults, t.TempDir()))
	faults.Inject(fake.CallThreadsCreate, fake.NewError(fake.KindFull, "quota"), 1)
	_, err := threads.Create(fake.ThreadSpec{})
	requireKind(t, err, fake.KindFull)
	_, err = threads.Create(fake.ThreadSpec{})
	requireNoError(t, err)
}
