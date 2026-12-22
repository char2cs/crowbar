package provisionrig

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/provisiongit"
)

type RetryFixture struct {
	R    *Rig
	Key  string
	Path string
	Sha  string
}

func (f RetryFixture) Call(state string) invocation.Call {
	call := f.R.Call()
	call.PendingThreadID = ""
	call.RetryOf = f.Key
	call.RetryState = state
	return call
}

func (f RetryFixture) State() string {
	return fmt.Sprintf(`{"kind":"provision","branch":%q,"sha":%q}`, FeatBranch, f.Sha)
}

func FailedFolder(
	t assertion.Reporter,
	repo *fake.Repo,
	root string,
) (f RetryFixture) {
	t.Helper()
	r := NewRig(t, repo, root)
	path := r.Path("feat-x.1")
	key := provisiongit.NewKeys().Worktree(r.Repo.Dir(), path)
	parent := r.RepoKey()
	thread := ThreadID
	r.Seed(spec.Spec{
		Key:       key,
		Parent:    &parent,
		Path:      &path,
		Style:     style.Style{Font: style.FontText, Label: FeatBranch, TitleFrom: style.TitleFromThread},
		State:     spec.State{Phase: spec.PhaseFailed, Detail: "Crowbar restarted"},
		ForThread: &thread,
	})
	r.Folders.Pinned["feat-x"] = path
	return RetryFixture{R: r, Key: key, Path: path, Sha: r.Head()}
}
