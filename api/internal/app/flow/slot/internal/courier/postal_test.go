package courier_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

const (
	spaceID   = "space-1"
	repoDir   = "repo"
	notesDir  = "notes"
	repoKey   = "repo-key"
	repoExt   = extension.ID("repo-owner")
	flowExt   = extension.ID("flow")
	otherExt  = extension.ID("other")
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
	answers map[extension.ID]answer
	calls   []string
	seen    map[extension.ID]inquiry.Call
	started chan extension.ID
}

func newCaller(
	answers map[extension.ID]answer,
) *fakeCaller {
	return &fakeCaller{
		answers: answers,
		seen:    map[extension.ID]inquiry.Call{},
		started: make(chan extension.ID, 8),
	}
}

func (f *fakeCaller) Slot(
	_ context.Context,
	id extension.ID,
	surface string,
	call inquiry.Call,
) (
	[]wittypes.SlotItem,
	error,
) {
	f.mu.Lock()
	f.calls = append(f.calls, string(id)+"@"+surface)
	f.seen[id] = call
	reply := f.answers[id]
	f.mu.Unlock()
	f.started <- id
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
	id extension.ID,
) inquiry.Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.seen[id]
}

type fakeExtensions struct {
	contributors []extension.ID
	submits      map[extension.ID]string
	err          error
}

func (f fakeExtensions) Footers(
	context.Context,
) (
	[]extension.ID,
	error,
) {
	return f.contributors, f.err
}

func (f fakeExtensions) DeclaresSubmit(
	_ context.Context,
	id extension.ID,
	submit string,
) (
	bool,
	error,
) {
	return f.submits[id] == submit, nil
}

type fakeFolders struct {
	tree tree.Tree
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
	built tree.Tree,
) {
	t.Helper()
	owned, err := domainfolder.New(repoDir, spaceID, domainfolder.ExtensionOwner(repoExt), repoKey)
	require.NoError(t, err)
	user, err := domainfolder.New(notesDir, spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = "Notes"
	built, err = tree.Empty(spaceID).InsertFolder(owned, 0)
	require.NoError(t, err)
	built, err = built.InsertFolder(user, 1)
	require.NoError(t, err)
	return built
}

type rig struct {
	flow    courier.Courier
	caller  *fakeCaller
	signals fakeSignals
	clock   *fakeClock
}

func newRig(
	t *testing.T,
	answers map[extension.ID]answer,
	clock *fakeClock,
) rig {
	t.Helper()
	caller := newCaller(answers)
	signals := fakeSignals{sent: make(chan event.Signal, 8)}
	extensions := fakeExtensions{
		contributors: []extension.ID{flowExt, repoExt, otherExt},
		submits:      map[extension.ID]string{repoExt: repoApply, flowExt: "flow.go", otherExt: "other.go"},
	}
	flow := courier.New(fakeFolders{tree: sampleTree(t)}, extensions, caller, signals, &fakeRevisions{}, clock)
	return rig{flow: flow, caller: caller, signals: signals, clock: clock}
}

func readyAnswers(
	t *testing.T,
) map[extension.ID]answer {
	t.Helper()
	return map[extension.ID]answer{
		repoExt:  {items: footerItem(t, repoApply, `[{"Id":"where","Label":"Where"}]`)},
		flowExt:  {items: footerItem(t, "flow.go", `[]`)},
		otherExt: {items: footerItem(t, "other.go", `[]`)},
	}
}

func extensionsOf(
	contributions []collection.Contribution,
) (
	ids []extension.ID,
) {
	ids = make([]extension.ID, 0, len(contributions))
	for _, one := range contributions {
		ids = append(ids, one.Extension)
	}
	return ids
}

func TestPullHoldsNothingBetweenCalls(t *testing.T) {
	r := newRig(t, readyAnswers(t), &fakeClock{})

	for range 2 {
		_, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})
		require.NoError(t, err)
	}

	require.Len(t, r.caller.called(), 6)
	require.Equal(t, []time.Duration{150 * time.Millisecond, 150 * time.Millisecond}, r.clock.delays)
}

func TestPullWithoutContributorsCallsNobody(t *testing.T) {
	caller := newCaller(nil)
	flow := courier.New(fakeFolders{tree: sampleTree(t)}, fakeExtensions{}, caller, fakeSignals{}, &fakeRevisions{}, &fakeClock{})

	got, err := flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Empty(t, got)
	require.Empty(t, caller.called())
}
