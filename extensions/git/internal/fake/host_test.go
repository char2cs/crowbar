package fake_test

import (
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

func TestHostSharesFaultsAcrossFakes(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	host.Faults.Inject(fault.CallEventsEmit, fault.NewError(fault.KindFull, "outbox"), 1)
	_, err := host.Storage.Set("k", nil, nil)
	expect.Kind(t, err, fault.KindFull)
	expect.Kind(t, host.Events.Emit("e", "{}"), fault.KindFull)
}

func TestHostSharesOneClock(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	waitID := host.Calls.Pending(1000, turn.ToolResult{Text: "late"}, "wt")
	expect.NoError(t, host.Fs.Write("/w/lock", nil))
	host.Clock.Sleep(time.Second)
	host.Calls.Expire()
	completions := host.Calls.Completions()
	expect.Equal(t, len(completions), 1)
	expect.Equal(t, completions[0].WaitID, waitID)
	expect.Equal(t, completions[0].TimedOut, true)
	lock, err := host.Fs.Stat("/w/lock")
	expect.NoError(t, err)
	expect.Equal(t, lock.ModifiedMs > 0, true)
}

func TestHostFoldersAllocateUnderRoot(t *testing.T) {
	root := t.TempDir()
	host := fake.NewHost(root)
	path, err := host.Folders.AllocatePath("s1", "feat")
	expect.NoError(t, err)
	expect.Equal(t, strings.HasPrefix(path, root), true)
}

func TestHostThreadsResolveFolders(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folder, err := host.Folders.Upsert(expect.RepoSpec("s1", "wt:/a"), nil)
	expect.NoError(t, err)
	id, err := host.Threads.Create(thread.ThreadSpec{SpaceID: "s1", Folder: "wt:/a"})
	expect.NoError(t, err)
	info, err := host.Threads.Get(id)
	expect.NoError(t, err)
	expect.Equal(t, *info.FolderID, folder.ID)
}

func TestHostRunsRealGitThroughExec(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	child, err := host.Exec.Run(process.Command{Template: "git", Args: []string{"--version"}})
	expect.NoError(t, err)
	stdout, _ := child.Output()
	expect.Equal(t, strings.HasPrefix(string(stdout), "git version"), true)
}
