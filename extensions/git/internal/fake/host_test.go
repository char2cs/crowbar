package fake_test

import (
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestHostSharesFaultsAcrossFakes(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fake.CallStorageSet, fake.NewError(fake.KindFull, "quota"), 1)
	host.Faults.Inject(fake.CallEventsEmit, fake.NewError(fake.KindFull, "outbox"), 1)
	_, err := host.Storage.Set("k", nil, nil)
	requireKind(t, err, fake.KindFull)
	requireKind(t, host.Events.Emit("e", "{}"), fake.KindFull)
}

func TestHostSharesOneClock(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	waitID := host.Calls.Pending(1000, fake.ToolResult{Text: "late"}, "wt")
	requireNoError(t, host.Fs.Write("/w/lock", nil))
	host.Clock.Sleep(time.Second)
	host.Calls.Expire()
	completions := host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, completions[0].WaitID, waitID)
	requireEqual(t, completions[0].TimedOut, true)
	lock, err := host.Fs.Stat("/w/lock")
	requireNoError(t, err)
	requireEqual(t, lock.ModifiedMs > 0, true)
}

func TestHostFoldersAllocateUnderRoot(t *testing.T) {
	root := t.TempDir()
	host := fake.NewHost(root)
	path, err := host.Folders.AllocatePath("s1", "feat")
	requireNoError(t, err)
	requireEqual(t, strings.HasPrefix(path, root), true)
}

func TestHostThreadsResolveFolders(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folder, err := host.Folders.Upsert(repoSpec("s1", "wt:/a"), nil)
	requireNoError(t, err)
	id, err := host.Threads.Create(fake.ThreadSpec{SpaceID: "s1", Folder: "wt:/a"})
	requireNoError(t, err)
	info, err := host.Threads.Get(id)
	requireNoError(t, err)
	requireEqual(t, *info.FolderID, folder.ID)
}

func TestHostRunsRealGitThroughExec(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	child, err := host.Exec.Run(fake.Command{Template: "git", Args: []string{"--version"}})
	requireNoError(t, err)
	stdout, _ := child.Output()
	requireEqual(t, strings.HasPrefix(string(stdout), "git version"), true)
}
