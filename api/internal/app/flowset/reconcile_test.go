package flowset_test

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flowset"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	removalSpace = "space-1"
	waitFor      = 10 * time.Second
	tick         = time.Millisecond
)

var errCallDied = errors.New("the call died")

type leavingContext struct {
	context.Context
	left  *atomic.Int64
	leave context.CancelFunc
}

func leavingAfter(
	t *testing.T,
	looks int64,
) leavingContext {
	t.Helper()
	ctx, leave := context.WithCancel(t.Context())
	t.Cleanup(leave)
	left := &atomic.Int64{}
	left.Store(looks)
	return leavingContext{Context: ctx, left: left, leave: leave}
}

func (c leavingContext) look() {
	if c.left.Add(-1) < 0 {
		c.leave()
	}
}

func (c leavingContext) Err() error {
	c.look()
	return c.Context.Err()
}

func (c leavingContext) Done() <-chan struct{} {
	c.look()
	return c.Context.Done()
}

func (c leavingContext) stayed() bool {
	return c.left.Load() >= 0
}

type removingHost struct {
	repos  *dependency.Repositories
	refuse error
	dies   bool
	stop   func()
}

func (h *removingHost) CallIn(
	_ context.Context,
	space string,
) (
	call shape.CallContext,
	err error,
) {
	call.SpaceID = space
	return call, nil
}

func (h *removingHost) SpaceOpened(string) {}

func (h *removingHost) SpaceClosed(
	context.Context,
	string,
) error {
	return nil
}

func (h *removingHost) ThreadOpened(thread.ID) {}

func (h *removingHost) ThreadClosed(thread.ID) {}

func (h *removingHost) Announce(
	context.Context,
	domainextension.ID,
	string,
	string,
	string,
) error {
	return nil
}

func (h *removingHost) Action(
	ctx context.Context,
	_ domainextension.ID,
	_ string,
	_ event.Origin,
	call shape.CallContext,
	_ string,
) (
	result wittypes.ActionResult,
	err error,
) {
	if h.stop != nil {
		h.stop()
		<-ctx.Done()
	}
	if h.dies {
		lapsed := problem.Problem{Code: problem.Timeout, Message: "timed out"}
		return result, errors.Join(errCallDied, h.repos.Operation.Extension.Lapse(ctx, call.Operation, lapsed))
	}
	if h.refuse != nil {
		return result, h.refuse
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	folders := h.repos.Folder.Extension.Folders
	return result, folders.Remove(ctx, "git", call.SpaceID, domainfolder.Key(call.FolderKey))
}

func (h *removingHost) Prepare(
	context.Context,
	domainextension.ID,
	string,
	event.Origin,
	shape.CallContext,
	string,
) (
	result wittypes.ActionResult,
	err error,
) {
	return result, nil
}

func (h *removingHost) HeldAction(
	domainextension.ID,
	string,
) bool {
	return true
}

type removalWorld struct {
	t     *testing.T
	flows *flowset.Flows
	repos *dependency.Repositories
	host  *removingHost
}

func newRemovalWorld(
	t *testing.T,
	refuse error,
) *removalWorld {
	t.Helper()
	host := &removingHost{refuse: refuse}
	flows, repos := newFlowsWith(t, extension.Extension{Display: localDisplay{}, Process: idleProcess{}, Action: host, Space: host})
	host.repos = repos
	_, err := repos.Space.Creator.Create(t.Context(), removalSpace, "Space", t.TempDir(), "")
	require.NoError(t, err)
	return &removalWorld{t: t, flows: flows, repos: repos, host: host}
}

func (w *removalWorld) worktree(
	name string,
) domainfolder.Folder {
	w.t.Helper()
	made, err := w.repos.Folder.Extension.Folders.Upsert(w.t.Context(), "git", owned.Spec{
		SpaceID: removalSpace,
		Key:     domainfolder.Key(name),
		Path:    filepath.Join(w.t.TempDir(), name),
		State:   domainfolder.Ready(),
	}, 0)
	require.NoError(w.t, err)
	return made
}

func (w *removalWorld) stands(
	id string,
) bool {
	w.t.Helper()
	_, found, err := w.repos.Folder.Folder(w.t.Context(), removalSpace, id)
	require.NoError(w.t, err)
	return found
}

func (w *removalWorld) operation(
	id string,
) *domainoperation.Operation {
	op, err := w.repos.Operation.Reader.Get(context.Background(), id)
	if err != nil {
		return nil
	}
	return op
}

func (w *removalWorld) hold(
	ctx context.Context,
	held domainfolder.Folder,
) (
	id string,
	err error,
) {
	id = uuid.NewString()
	return id, w.flows.Reconcile.Removals.Hold(ctx, call.HoldRequest{
		ID:            id,
		Action:        "git.discard",
		Space:         removalSpace,
		Folder:        held.ID,
		Consent:       consent.KeepWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	})
}

func (w *removalWorld) hidden() (
	folders []string,
) {
	w.t.Helper()
	targets, err := w.repos.Operation.Intents.HiddenTargets(w.t.Context())
	require.NoError(w.t, err)
	for _, target := range targets {
		folders = append(folders, target.Folder)
	}
	return folders
}

func (w *removalWorld) requireEnd(
	id string,
	want domainoperation.State,
) {
	w.t.Helper()
	require.Eventually(w.t, func() bool {
		op := w.operation(id)
		return op != nil && op.State == want
	}, waitFor, tick)
	assert.Empty(w.t, w.hidden())
}

func TestRegression_ARemovalIsFinishedWhereverItsRequestEnds(t *testing.T) {
	w := newRemovalWorld(t, nil)
	for looks := int64(1); ; looks++ {
		held := w.worktree("tree-" + strconv.FormatInt(looks, 10))
		ctx := leavingAfter(t, looks)

		id, _ := w.hold(ctx, held)

		w.requireEnd(id, domainoperation.Succeeded)
		assert.False(t, w.stands(held.ID), "looks %d", looks)
		if ctx.stayed() {
			return
		}
	}
}

func TestRegression_ARefusedRemovalShowsAgainWhereverItsRequestEnds(t *testing.T) {
	w := newRemovalWorld(t, problem.New(problem.Conflict, "work at risk"))
	held := w.worktree("tree")
	for looks := int64(1); ; looks++ {
		ctx := leavingAfter(t, looks)

		id, _ := w.hold(ctx, held)

		w.requireEnd(id, domainoperation.Failed)
		assert.True(t, w.stands(held.ID), "looks %d", looks)
		if ctx.stayed() {
			return
		}
	}
}

func TestRegression_ARemovalWhoseCallDiedShowsAgainWithoutARestart(t *testing.T) {
	w := newRemovalWorld(t, nil)
	w.host.dies = true
	held := w.worktree("tree")

	id, err := w.hold(t.Context(), held)

	require.ErrorIs(t, err, errCallDied)
	w.requireEnd(id, domainoperation.Failed)
	assert.True(t, w.stands(held.ID))
}

func TestARemovalWhoseRequestHasAlreadyEndedIsNotBegun(t *testing.T) {
	w := newRemovalWorld(t, nil)
	held := w.worktree("tree")

	id, err := w.hold(leavingAfter(t, 0), held)

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, w.operation(id))
	assert.True(t, w.stands(held.ID))
}

func TestARemovalTheDaemonStopsIsLeftForTheNextStart(t *testing.T) {
	w := newRemovalWorld(t, nil)
	held := w.worktree("tree")
	w.host.stop = w.flows.Lifecycle.Cancel

	id, err := w.hold(t.Context(), held)

	require.ErrorIs(t, err, context.Canceled)
	require.NotNil(t, w.operation(id))
	assert.Equal(t, domainoperation.Running, w.operation(id).State)
	assert.True(t, w.stands(held.ID))
}

func TestNew_WiresReconcileFlows(t *testing.T) {
	flows := newFlows(t)

	assertWired(t, reflectOf(flows.Reconcile), "Reconcile")
}
