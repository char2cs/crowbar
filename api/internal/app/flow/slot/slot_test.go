package slot_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	spaceID   = "space-1"
	repoDir   = "repo"
	notesDir  = "notes"
	repoKey   = "repo-key"
	repoExt   = domain.ExtensionID("repo-owner")
	flowExt   = domain.ExtensionID("flow")
	otherExt  = domain.ExtensionID("other")
	repoApply = "repo.new-thread"
)

var errBoom = errors.New("boom")

type answer struct {
	items   []wittypes.SlotItem
	err     error
	release <-chan struct{}
}

type fakeCaller struct {
	mu      sync.Mutex
	answers map[domain.ExtensionID]answer
	calls   []string
	seen    map[domain.ExtensionID]slot.Call
	started chan domain.ExtensionID
}

func newCaller(
	answers map[domain.ExtensionID]answer,
) *fakeCaller {
	return &fakeCaller{
		answers: answers,
		seen:    map[domain.ExtensionID]slot.Call{},
		started: make(chan domain.ExtensionID, 8),
	}
}

func (f *fakeCaller) Slot(
	_ context.Context,
	extension domain.ExtensionID,
	surface string,
	call slot.Call,
) (
	[]wittypes.SlotItem,
	error,
) {
	f.mu.Lock()
	f.calls = append(f.calls, string(extension)+"@"+surface)
	f.seen[extension] = call
	reply := f.answers[extension]
	f.mu.Unlock()
	f.started <- extension
	if reply.release != nil {
		<-reply.release
	}
	return reply.items, reply.err
}

func (f *fakeCaller) called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeCaller) calledWith(
	extension domain.ExtensionID,
) slot.Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.seen[extension]
}

type fakeExtensions struct {
	contributors []domain.ExtensionID
	submits      map[domain.ExtensionID]string
	err          error
}

func (f fakeExtensions) Footers(
	context.Context,
) (
	[]domain.ExtensionID,
	error,
) {
	return f.contributors, f.err
}

func (f fakeExtensions) DeclaresSubmit(
	_ context.Context,
	extension domain.ExtensionID,
	submit string,
) (
	bool,
	error,
) {
	return f.submits[extension] == submit, nil
}

type fakeFolders struct {
	tree domainfolder.Tree
	err  error
}

func (f fakeFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: f.tree}, f.err
}

type fakeSignals struct {
	sent chan event.Signal
}

func (f fakeSignals) Signal(
	sig event.Signal,
) {
	f.sent <- sig
}

type fakeRevisions struct {
	mu   sync.Mutex
	last uint64
}

func (f *fakeRevisions) Advance(
	string,
) uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.last++
	return f.last
}

type fakeClock struct {
	expired bool
	delays  []time.Duration
}

func (f *fakeClock) After(
	delay time.Duration,
) (
	fired <-chan time.Time,
) {
	f.delays = append(f.delays, delay)
	ready := make(chan time.Time, 1)
	fired = ready
	if f.expired {
		ready <- time.Time{}
	}
	return fired
}

func footerItem(
	t *testing.T,
	submit string,
	fieldsJSON string,
) (
	items []wittypes.SlotItem,
) {
	t.Helper()
	footer := wittypes.Footer{Submit: submit}
	require.NoError(t, json.Unmarshal([]byte(`{"Fields":`+fieldsJSON+`}`), &footer))
	return []wittypes.SlotItem{wittypes.SlotItemFooter{Value: footer}}
}

func sampleTree(
	t *testing.T,
) (
	built domainfolder.Tree,
) {
	t.Helper()
	owned, err := domainfolder.New(repoDir, spaceID, domainfolder.ExtensionOwner(repoExt), repoKey)
	require.NoError(t, err)
	user, err := domainfolder.New(notesDir, spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = "Notes"
	built, err = domainfolder.Empty(spaceID).InsertFolder(owned, 0)
	require.NoError(t, err)
	built, err = built.InsertFolder(user, 1)
	require.NoError(t, err)
	return built
}

type rig struct {
	flow    *slot.Slot
	caller  *fakeCaller
	signals fakeSignals
	clock   *fakeClock
}

func newRig(
	t *testing.T,
	answers map[domain.ExtensionID]answer,
	clock *fakeClock,
) rig {
	t.Helper()
	caller := newCaller(answers)
	signals := fakeSignals{sent: make(chan event.Signal, 8)}
	extensions := fakeExtensions{
		contributors: []domain.ExtensionID{flowExt, repoExt, otherExt},
		submits:      map[domain.ExtensionID]string{repoExt: repoApply, flowExt: "flow.go", otherExt: "other.go"},
	}
	flow := slot.New(fakeFolders{tree: sampleTree(t)}, extensions, caller, signals, &fakeRevisions{}, clock)
	return rig{flow: flow, caller: caller, signals: signals, clock: clock}
}

func readyAnswers(
	t *testing.T,
) map[domain.ExtensionID]answer {
	t.Helper()
	return map[domain.ExtensionID]answer{
		repoExt:  {items: footerItem(t, repoApply, `[{"Id":"where","Label":"Where"}]`)},
		flowExt:  {items: footerItem(t, "flow.go", `[]`)},
		otherExt: {items: footerItem(t, "other.go", `[]`)},
	}
}

func extensionsOf(
	contributions []slot.Contribution,
) (
	ids []domain.ExtensionID,
) {
	ids = make([]domain.ExtensionID, 0, len(contributions))
	for _, one := range contributions {
		ids = append(ids, one.Extension)
	}
	return ids
}

func TestPullHoldsNothingBetweenCalls(t *testing.T) {
	r := newRig(t, readyAnswers(t), &fakeClock{})

	for range 2 {
		_, err := r.flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: repoDir, Mode: "new"})
		require.NoError(t, err)
	}

	require.Len(t, r.caller.called(), 6)
	require.Equal(t, []time.Duration{150 * time.Millisecond, 150 * time.Millisecond}, r.clock.delays)
}

func TestPullWithoutContributorsCallsNobody(t *testing.T) {
	caller := newCaller(nil)
	flow := slot.New(fakeFolders{tree: sampleTree(t)}, fakeExtensions{}, caller, fakeSignals{}, &fakeRevisions{}, &fakeClock{})

	got, err := flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Empty(t, got)
	require.Empty(t, caller.called())
}
