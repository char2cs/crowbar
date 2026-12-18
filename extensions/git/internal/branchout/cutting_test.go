package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type unusable struct {
	name   string
	queued bool
	call   func(r *rig) invocation.Call
	fault  fake.CallName
	want   problem.ErrorKind
}

func TestCutRejectsWhatItCannotRun(t *testing.T) {
	tests := []unusable{
		{name: "nothing pending", call: (*rig).call, want: problem.KindInvalid},
		{name: "no working directory", queued: true, call: withoutCheckout, want: problem.KindInvalid},
		{name: "no folder to hang the branch under", queued: true, call: withoutFolder, want: problem.KindInvalid},
		{name: "thread unreadable", queued: true, call: (*rig).call, fault: fake.CallThreadsGet, want: problem.KindFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireUnusable(t, tt)
		})
	}
}

func withoutCheckout(r *rig) invocation.Call {
	call := r.call()
	call.CWD = ""
	return call
}

func withoutFolder(r *rig) invocation.Call {
	call := r.call()
	call.FolderKey = ""
	return call
}

func requireUnusable(
	t *testing.T,
	tt unusable,
) {
	t.Helper()
	r := newRig(t)
	if tt.queued {
		r.queue()
	}
	if tt.fault != "" {
		r.fail(tt.fault)
	}
	_, err := r.service.Cut(tt.call(r), cutValues)
	requireKind(t, problem.AsError(err), tt.want)
	requireEqual(t, len(r.host.Operations.Started()), 0)
}

func TestCutPlacesTheFolderUnderTheThreadsOwnedFolder(t *testing.T) {
	r := newRig(t)
	key, path := r.queue()
	call := r.call()
	call.FolderKey = "user-folder"
	call.OwnedFolder = r.repoKey()
	if _, err := r.service.Cut(call, cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	folder, found := r.folder(key)
	if !found {
		t.Fatalf("no folder %s", key)
	}
	requireEqual(t, *folder.Spec.Parent, r.repoKey())
	requireEqual(t, *folder.Spec.ForThread, threadID)
	requireEqual(t, *folder.Spec.Path, path)
	requireEqual(t, folder.Spec.State.Phase, fake.PhaseReady)
	requireEqual(t, folder.Spec.Style.Label, cutBranch)
	requireEqual(t, folder.Spec.Style.Font, "text")
	requireEqual(t, folder.Spec.Style.TitleFrom, "thread")
}
