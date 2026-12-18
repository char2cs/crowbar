package retryfix

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/spawnfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

type RetryFixture struct {
	R    *rootfix.Rig
	Key  string
	Path string
	Sha  string
}

func FailedFolder(t *testing.T) (f RetryFixture) {
	t.Helper()
	r := rootfix.NewRig(t)
	path := r.Path("feat-x.1")
	key := rootfix.TestKeys{}.Worktree(r.Repo.Dir(), path)
	parent := r.RepoKey()
	thread := rootfix.ThreadID
	r.Seed(spec.Spec{
		Key:       key,
		Parent:    &parent,
		Path:      &path,
		Style:     style.Style{Font: style.FontText, Label: spawnfix.FeatBranch, TitleFrom: style.TitleFromThread},
		State:     spec.State{Phase: spec.PhaseFailed, Detail: "Crowbar restarted"},
		ForThread: &thread,
	})
	r.Folders.Pinned["feat-x"] = path
	return RetryFixture{R: r, Key: key, Path: path, Sha: r.Head()}
}

func (f RetryFixture) Call(state string) invocation.Call {
	call := f.R.Call()
	call.PendingThreadID = ""
	call.RetryOf = f.Key
	call.RetryState = state
	return call
}

func (f RetryFixture) State() string {
	return fmt.Sprintf(`{"kind":"provision","branch":%q,"sha":%q}`, spawnfix.FeatBranch, f.Sha)
}
