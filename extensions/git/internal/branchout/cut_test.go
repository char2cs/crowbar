package branchout_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

const operationKind = "git.worktree-add"

func TestCutMakesTheBranchInANewWorktree(t *testing.T) {
	r := newRig(t)
	_, path := r.queue()
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), cutBranch)
	requireEqual(t, r.repo.Git("-C", path, "rev-parse", "HEAD"), r.head())
	operation, outcome := r.operation()
	requireEqual(t, operation.Kind(), operationKind)
	requireEqual(t, *operation.Thread(), threadID)
	requireEqual(t, outcome.Succeeded, true)
}

type breakage struct {
	name  string
	setup func(r *rig)
	fault fault.CallName
	want  problem.ErrorKind
}

func TestCutFailureLeavesNothingBehind(t *testing.T) {
	tests := []breakage{
		{name: "branch already exists", setup: takeBranch, want: problem.KindFailed},
		{name: "branch exists in another case", setup: takeBranchInAnotherCase, want: problem.KindFailed},
		{name: "notice cannot be set", fault: fault.CallDecorationsSet, want: problem.KindFailed},
		{name: "folder cannot be upserted", fault: fault.CallFoldersUpsert, want: problem.KindFailed},
		{name: "the grant is not approved", setup: denyProcess, want: problem.KindNeedsApproval},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireClean(t, tt)
		})
	}
}

func takeBranch(r *rig) {
	r.repo.Git("branch", cutBranch)
}

func takeBranchInAnotherCase(r *rig) {
	r.repo.Git("branch", strings.ToUpper(cutBranch))
}

func TestCutSaysInPlainWordsThatTheNameIsTaken(t *testing.T) {
	r := newRig(t)
	r.queue()
	takeBranchInAnotherCase(r)
	_, err := r.service.Cut(r.call(), cutValues)
	requireEqual(t, err.Error(), problem.Failed(fmt.Sprintf("a branch named %q already exists", cutBranch)).Error())
}

func denyProcess(r *rig) {
	r.worktrees.failure = problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
}

func requireClean(
	t *testing.T,
	tt breakage,
) {
	t.Helper()
	r := newRig(t)
	key, path := r.queue()
	if tt.setup != nil {
		tt.setup(r)
	}
	if tt.fault != "" {
		r.fail(tt.fault)
	}
	_, err := r.service.Cut(r.call(), cutValues)
	requireKind(t, err, tt.want)
	if _, found := r.folder(key); found {
		t.Fatalf("folder %s left behind", key)
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Fatalf("worktree %s left behind", path)
	}
	_, outcome := r.operation()
	requireEqual(t, outcome.Succeeded, false)
}

func TestCutReportsAnOperationThatCannotStart(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.fail(fault.CallOperationsStart)
	_, err := r.service.Cut(r.call(), cutValues)
	requireKind(t, err, problem.KindFailed)
	requireEqual(t, len(r.host.Operations.Started()), 0)
}

func TestCutWarnsWhenTheOperationCannotFinish(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.fail(fault.CallOperationFinish)
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, len(r.log.messages), 1)
}

func TestRetryQueuesAFreshCutOnANewPath(t *testing.T) {
	r := newRig(t)
	_, first := r.queue()
	r.repo.Git("branch", cutBranch)
	if _, err := r.service.Cut(r.call(), cutValues); err == nil {
		t.Fatal("cut should have failed")
	}
	delete(r.threads.pending, threadID)
	if _, err := r.service.Retry(r.call(), cutValues); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	moves := r.host.Threads.Moves()
	requireEqual(t, len(moves), 1)
	requireEqual(t, *moves[0].Prepare, cutAction)
	requireEqual(t, *moves[0].PrepareValues, cutValues)
	allocations := r.host.Folders.Allocations()
	requireEqual(t, len(allocations), 1)
	requireEqual(t, moves[0].Folder, r.repoKey()+worktreeMark+allocations[0].Path)
	requireEqual(t, allocations[0].Path == first, false)
	requireEqual(t, r.notice().Text, "Becoming a branch after this turn")
}

func TestCutFromOutsideStartsAtTheRepositorysDefaultBranch(t *testing.T) {
	r := newRig(t)
	key, path := r.queue()
	first := r.head()
	r.repo.Git("commit", "--allow-empty", "-m", "later")
	r.origins.start = first
	r.origins.parent = r.repoKey() + branchMark + mainBranch
	if _, err := r.service.Cut(r.outside(), r.outsideValues(cutBranch)); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "rev-parse", "HEAD"), first)
	folder, found := r.folder(key)
	requireEqual(t, found, true)
	requireEqual(t, *folder.Spec.Parent, r.repoKey()+branchMark+mainBranch)
	requireEqual(t, *folder.Spec.ForThread, threadID)
}

func TestCutFromOutsideReportsAParentThatCannotBeRead(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.origins.failure = errors.New("no list")
	if _, err := r.service.Cut(r.outside(), r.outsideValues(cutBranch)); err == nil {
		t.Fatal("Cut should report the failure")
	}
	requireEqual(t, len(r.host.Operations.Started()), 0)
}

func TestRetryKeepsTheRepository(t *testing.T) {
	r := newRig(t)
	r.drawTwoRepositories()
	r.queue()
	takeBranch(r)
	r.origins.start = mainBranch
	if _, err := r.service.Cut(r.outside(), r.outsideValues(cutBranch)); err == nil {
		t.Fatal("cut should have failed")
	}
	requireEqual(t, *r.notice().Action, retryAction)
	requireEqual(t, r.notice().Params[1].Value, r.repoKey())
	delete(r.threads.pending, threadID)
	if _, err := r.service.Retry(r.outside(), r.outsideValues(cutBranch)); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	r.requireQueuedFromOutside(cutBranch)
}

func TestRetryRefusesARepositoryThatIsGone(t *testing.T) {
	r := newRig(t)
	r.drawOtherRepository()
	_, err := r.service.Retry(r.outside(), r.outsideValues(cutBranch))
	requireKind(t, err, problem.KindRefused)
	r.requireNothingQueued()
}

func TestRetryRefusesOutsideARepository(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Retry(r.callAt("folder-1"), cutValues)
	requireKind(t, err, problem.KindRefused)
	r.requireNothingQueued()
}

func TestCutReturnsTheNoteForTheMoveReminder(t *testing.T) {
	r := newRig(t)
	r.queue()
	fork := r.head()
	result, err := r.service.Cut(r.call(), cutValues)
	if err != nil {
		t.Fatalf("Cut: %v", err)
	}
	var value struct {
		Note string `json:"note"`
	}
	if err = codec.DecodeJSON([]byte(result.Value), &value); err != nil {
		t.Fatalf("decode %q: %v", result.Value, err)
	}
	requireEqual(t, value.Note, "You are on branch feat, which starts from commit "+fork+". This branch is yours: "+
		"if its name does not say what the work is, rename it with set_branch_name to a short descriptive one.")
	requireEqual(t, result.Then == nil, true)
}

func TestNoteResultCodec(t *testing.T) {
	result, err := branchout.NoteResult(`say "hi"`)
	if err != nil {
		t.Fatalf("note result: %v", err)
	}
	requireEqual(t, result.Value, `{"note":"say \"hi\""}`)
}

func TestCutNeedsWellFormedValues(t *testing.T) {
	tests := []string{`{`, `{}`, ``, `{"branch":""}`}
	for _, values := range tests {
		t.Run(values, func(t *testing.T) {
			r := newRig(t)
			r.queue()
			_, err := r.service.Cut(r.call(), values)
			requireKind(t, err, problem.KindInvalid)
			requireEqual(t, len(r.host.Operations.Started()), 0)
		})
	}
}

func TestRetryNeedsWellFormedValues(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Retry(r.call(), `{`)
	requireKind(t, err, problem.KindInvalid)
	r.requireNothingQueued()
}

func TestRetryGeneratesANameWhenTheNoticeCarriedNone(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.Retry(r.call(), ``); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	r.requireQueued("chat-aaaa1111")
}

func TestCutValuesCodec(t *testing.T) {
	encoded, err := branchout.EncodeCutValues("feat")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	requireEqual(t, encoded, `{"branch":"feat"}`)
	branch, err := branchout.DecodeCutValues(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, branch, "feat")
	_, err = branchout.DecodeCutValues(`{"branch":3}`)
	requireKind(t, err, problem.KindInvalid)
}

type unusable struct {
	name   string
	queued bool
	call   func(r *rig) invocation.Call
	fault  fault.CallName
	want   problem.ErrorKind
}

func TestCutRejectsWhatItCannotRun(t *testing.T) {
	tests := []unusable{
		{name: "nothing pending", call: (*rig).call, want: problem.KindInvalid},
		{name: "no working directory", queued: true, call: withoutCheckout, want: problem.KindInvalid},
		{name: "no folder to hang the branch under", queued: true, call: withoutFolder, want: problem.KindInvalid},
		{name: "thread unreadable", queued: true, call: (*rig).call, fault: fault.CallThreadsGet, want: problem.KindFailed},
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
	requireEqual(t, folder.Spec.State.Phase, fakefolder.PhaseReady)
	requireEqual(t, folder.Spec.Style.Label, cutBranch)
	requireEqual(t, folder.Spec.Style.Font, "text")
	requireEqual(t, folder.Spec.Style.TitleFrom, "thread")
}
