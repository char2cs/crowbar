package extension_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type placedThreads struct {
	threadReader
}

func (placedThreads) Get(
	_ context.Context,
	id thread.ID,
) (
	threadview.ThreadInfo,
	error,
) {
	if id != "thread-1" {
		return threadview.ThreadInfo{}, fault.NotFound{What: id.String()}
	}
	return threadview.ThreadInfo{ID: id, SpaceID: spaceOne}, nil
}

func carrying(
	t *testing.T,
) (
	r *rig,
) {
	t.Helper()
	r = newRig(t)
	r.ports.Threads.Reader = placedThreads{}
	r.ports.Spaces = unreadableSpaces{Set: Set{spaces: []space.Space{{ID: spaceOne, Root: "/spaces/one"}}}}
	r.ports.Folders.Lister = unlistedRows{ownedFolders{folders: []folder.Folder{{ID: "folder-1", OwnerKey: "worktree-a", Path: "/spaces/one/a"}}}}
	r.restart(t, nil)
	return r
}

type destination struct {
	event  string
	space  string
	root   string
	folder string
	key    string
	thread string
	cwd    string
}

func text(
	held *string,
) string {
	if held == nil {
		return ""
	}
	return *held
}

func destinations(
	t *testing.T,
	calls []guestCall,
) (
	reached []destination,
) {
	t.Helper()
	for _, call := range calls {
		name, isName := call.args[1].(string)
		wired, isContext := call.args[3].(wittypes.Context)
		require.True(t, isName && isContext)
		reached = append(reached, destination{
			event:  name,
			space:  wired.SpaceId,
			root:   wired.SpaceRoot,
			folder: text(wired.FolderId),
			key:    text(wired.FolderKey),
			thread: text(wired.ThreadId),
			cwd:    text(wired.Cwd),
		})
	}
	return reached
}

func TestCarry(t *testing.T) {
	tests := []struct {
		name   string
		errand courier.Errand
		want   []destination
	}{
		{
			name:   "an event about a space",
			errand: courier.Errand{Extension: demoID, Event: "extension.activated", SpaceID: spaceOne},
			want:   []destination{{event: "extension.activated", space: spaceOne, root: "/spaces/one"}},
		},
		{
			name:   "an event about a folder is placed in it",
			errand: courier.Errand{Extension: demoID, Event: "fs.changed", SpaceID: spaceOne, FolderKey: "worktree-a"},
			want:   []destination{{event: "fs.changed", space: spaceOne, root: "/spaces/one", folder: "folder-1", key: "worktree-a", cwd: "/spaces/one/a"}},
		},
		{
			name:   "an event about a thread finds the space of the thread",
			errand: courier.Errand{Extension: demoID, Event: "timer:poll", ThreadID: "thread-1"},
			want:   []destination{{event: "timer:poll", space: spaceOne, root: "/spaces/one", thread: "thread-1"}},
		},
		{name: "a space deleted while the event waited", errand: courier.Errand{Extension: demoID, Event: "timer:poll", SpaceID: "gone-1"}},
		{name: "a folder removed while the event waited", errand: courier.Errand{Extension: demoID, Event: "fs.changed", SpaceID: spaceOne, FolderKey: "worktree-b"}},
		{name: "a thread deleted while the event waited", errand: courier.Errand{Extension: demoID, Event: "timer:poll", ThreadID: "thread-2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := carrying(t)
			r.turnOn(t)

			extension.NewCarrier(t, r.ext).Carry(t.Context(), tt.errand)

			require.Equal(t, tt.want, destinations(t, r.guest.called("on-event")))
		})
	}
}

func TestCarryLeavesAnExtensionThatIsOffAlone(t *testing.T) {
	r := carrying(t)
	r.install(t)

	extension.NewCarrier(t, r.ext).Carry(t.Context(), courier.Errand{Extension: demoID, Event: "timer:poll", SpaceID: spaceOne})

	require.Empty(t, r.guest.called("on-event"))
}

func TestCarryReportsAnEventThatFailedButNotOneCrowbarStopped(t *testing.T) {
	tests := []struct {
		name     string
		during   func(stop context.CancelFunc) func()
		reported bool
	}{
		{name: "the extension crashed", during: func(context.CancelFunc) func() { return nil }, reported: true},
		{name: "crowbar is stopping", during: func(stop context.CancelFunc) func() { return stop }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logged bytes.Buffer
			r := carrying(t)
			r.ports.Logger = slog.New(slog.NewTextHandler(&logged, nil))
			r.restart(t, nil)
			r.turnOn(t)
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			r.guest.failure = &crash.Error{Action: "action", Cause: context.Canceled}
			r.guest.during = tt.during(stop)

			extension.NewCarrier(t, r.ext).Carry(ctx, courier.Errand{Extension: demoID, Event: "timer:poll", SpaceID: spaceOne})

			require.Len(t, r.guest.called("on-event"), 1)
			require.Equal(t, tt.reported, strings.Contains(logged.String(), "event not delivered"))
		})
	}
}

func signalFolder(
	ctx context.Context,
	r *rig,
	call scope.ContextCall,
) error {
	return r.ext.Dispatch.Signal(ctx, demoID, "fs.changed", call.Cwd, "{}", call)
}

func tellFolder(
	ctx context.Context,
	r *rig,
	call scope.ContextCall,
) error {
	return r.ext.Dispatch.Event(ctx, demoID, "e1", "fs.changed", "{}", call)
}

type jobCase struct {
	name    string
	stopped string
	fail    func(ctx context.Context, r *rig, call scope.ContextCall) error
}

func callAt(
	path string,
) (
	call scope.ContextCall,
) {
	call = inSpaceOne()
	call.Cwd = path
	return call
}

func TestABackgroundJobThatKeepsCrashingIsSwitchedOffAlone(t *testing.T) {
	tests := []jobCase{
		{name: "a signal", fail: signalFolder, stopped: "fs.changed in /spaces/one/big"},
		{name: "an event", fail: tellFolder, stopped: "fs.changed in /spaces/one/big #e1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt jobCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.ext.Space.SpaceOpened(spaceOne)
	r.guest.failure = &crash.Error{Action: "on-event", Cause: budget.ErrCPUBudget}
	for range ceiling.FailuresInARow {
		require.ErrorIs(t, tt.fail(t.Context(), r, callAt("/spaces/one/big")), fault.ErrFailed)
	}
	r.guest.failure = nil

	require.NoError(t, tt.fail(t.Context(), r, callAt("/spaces/one/big")), "a job that is off is passed over")
	require.Len(t, r.guest.called("on-event"), ceiling.FailuresInARow)
	require.NoError(t, tt.fail(t.Context(), r, callAt("/spaces/one/small")))
	require.Len(t, r.guest.called("on-event"), ceiling.FailuresInARow+1)
	require.NoError(t, r.callTimes(t, 1))
	stopped := []domainhealth.StoppedJob{{Name: tt.stopped, Reason: "out of CPU time"}}
	require.Equal(t, domainhealth.Health{State: domainhealth.StateHealthy, Stopped: stopped}, r.ext.Registry.Health(demoID))
	require.Contains(t, r.signals.named(event.ExtensionChanged), event.Signal{Name: event.ExtensionChanged, Target: demoID.String()})

	timers := extension.RecordTimers(t, r.ext)
	errands := extension.RecordErrands(t, r.ext)
	r.ext.Power.Restart(demoID)

	require.Equal(t, domainhealth.Health{State: domainhealth.StateHealthy}, r.ext.Registry.Health(demoID))
	require.Empty(t, timers.Events(), "its timers were never stopped")
	require.Equal(t, activationsIn(spaceOne), errands.Sent)
	require.NoError(t, tt.fail(t.Context(), r, callAt("/spaces/one/big")))
	require.Len(t, r.guest.called("on-event"), ceiling.FailuresInARow+2)
}

func TestAnExtensionIsEnabledWithoutWaitingForItsActivation(t *testing.T) {
	r := carrying(t)
	r.install(t)
	activating, release := make(chan struct{}, 1), make(chan struct{})
	r.guest.during = func() {
		if len(r.guest.called("on-event")) == 0 {
			return
		}
		activating <- struct{}{}
		<-release
	}
	r.ext.Space.SpaceOpened(spaceOne)

	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	<-activating
	close(release)
	require.Equal(t, []destination{{event: "extension.activated", space: spaceOne, root: "/spaces/one"}}, destinations(t, r.guest.called("on-event")))
}

func TestAnEventSpreadOverFoldersReachesEachOnItsOwn(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	reached := make(chan struct{}, 1)
	r.guest.within = func(ctx context.Context) {
		if len(r.guest.called("on-event")) > 1 {
			reached <- struct{}{}
			return
		}
		result, err := r.guest.hosts[0].Events.Spread(ctx, "timer:poll", spaceOne, []string{"worktree-a", "worktree-b"})
		require.NoError(t, err)
		require.False(t, result.Failed)
	}

	require.NoError(t, r.ext.Dispatch.Event(t.Context(), demoID, "evt-1", "space.opened", "{}", inSpaceOne()))

	<-reached
	require.Equal(t, []destination{
		{event: "space.opened", space: spaceOne, root: "/spaces/one"},
		{event: "timer:poll", space: spaceOne, root: "/spaces/one", folder: "folder-1", key: "worktree-a", cwd: "/spaces/one/a"},
	}, destinations(t, r.guest.called("on-event")))
}

type jobSender struct {
	mu     sync.Mutex
	held   []courier.Errand
	told   chan courier.Errand
	refuse error
}

func newJobSender(
	receipts ...string,
) (
	sender *jobSender,
) {
	sender = &jobSender{told: make(chan courier.Errand, 16)}
	for _, receipt := range receipts {
		sender.held = append(sender.held, courier.Errand{
			Extension: demoID, Event: "job.ended", SpaceID: spaceOne,
			Payload: `{"key":"` + receipt + `"}`, Receipt: receipt, From: sender,
		})
	}
	return sender
}

func (s *jobSender) Undelivered(
	context.Context,
	domainextension.ID,
) (
	[]courier.Errand,
	error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.held), nil
}

func (s *jobSender) Delivered(
	_ context.Context,
	errand courier.Errand,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.told <- errand
	if s.refuse != nil {
		return s.refuse
	}
	s.held = slices.DeleteFunc(s.held, func(held courier.Errand) bool { return held.Receipt == errand.Receipt })
	return nil
}

func (s *jobSender) kept() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.held)
}

func trapped() error {
	return &crash.Error{Action: "on-event", Cause: errors.New("unreachable")}
}

type receiptCase struct {
	name    string
	failure error
	refusal wittypes.Error
	calls   int
	kept    int
}

func (tt receiptCase) check(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a")
	r.guest.failure, r.guest.refusal = tt.failure, tt.refusal

	extension.NewCarrier(t, r.ext).Carry(t.Context(), sender.held[0])

	require.Len(t, r.guest.called("on-event"), tt.calls)
	require.Equal(t, tt.kept, sender.kept())
}

func TestCarry_AnErrandWithAReceipt(t *testing.T) {
	tests := []receiptCase{
		{name: "is handled once and its sender told", calls: 1},
		{name: "stays with its sender when the call fails", failure: errors.New("no"), calls: 1, kept: 1},
		{name: "stays with its sender when the handler returns an error", refusal: wittypes.ErrorFailed{Value: "no"}, calls: 1, kept: 1},
		{name: "is dropped when it crashes the extension three times", failure: trapped(), calls: ceiling.FailuresInARow},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestCarry_TheExtensionReadsThePayloadAndTheReceipt(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a")

	extension.NewCarrier(t, r.ext).Carry(t.Context(), sender.held[0])

	call := r.guest.called("on-event")[0]
	require.Equal(t, []any{"a", "job.ended", `{"key":"a"}`}, call.args[:3])
	wired, ok := call.args[3].(wittypes.Context)
	require.True(t, ok)
	require.Equal(t, "a", text(wired.IdempotencyKey))
}

func TestCarry_AnErrandTheSenderNoLongerHoldsIsNotGivenAgain(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a")
	errand := sender.held[0]
	carrier := extension.NewCarrier(t, r.ext)

	carrier.Carry(t.Context(), errand)
	carrier.Carry(t.Context(), errand)

	require.Len(t, r.guest.called("on-event"), 1)
}

func TestCarry_ADroppedErrandIsShownAndTheNextOneArrives(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a", "b")
	carrier := extension.NewCarrier(t, r.ext)
	dropped, next := sender.held[0], sender.held[1]
	r.guest.failure = trapped()

	carrier.Carry(t.Context(), dropped)
	r.guest.failure = nil
	carrier.Carry(t.Context(), next)

	require.Zero(t, sender.kept())
	require.Len(t, r.guest.called("on-event"), ceiling.FailuresInARow+1)
	stopped := r.ext.Registry.Health(demoID).Stopped
	require.Len(t, stopped, 1)
	require.Equal(t, "job.ended in /spaces/one #a", stopped[0].Name)
	require.NotEmpty(t, stopped[0].Reason)
}

func TestCarry_AnExtensionThatIsOffGetsTheErrandWhenItIsTurnedOn(t *testing.T) {
	r := carrying(t)
	r.install(t)
	sender := newJobSender("a")
	extension.AddKeeper(t, r.ext, sender)

	extension.NewCarrier(t, r.ext).Carry(t.Context(), sender.held[0])

	require.Empty(t, r.guest.called("on-event"))
	require.Equal(t, 1, sender.kept())
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	require.Equal(t, "a", (<-sender.told).Receipt)
}

func TestCarry_AnErrandWhoseSenderWasNotToldIsGivenAgain(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a")
	sender.refuse = errors.New("the engine died")
	extension.NewCarrier(t, r.ext).Carry(t.Context(), sender.held[0])
	require.Equal(t, "a", (<-sender.told).Receipt)

	sender.refuse = nil
	r.restart(t, nil)
	extension.AddKeeper(t, r.ext, sender)
	_, err := r.ext.Process.Boot(t.Context())

	require.NoError(t, err)
	require.Equal(t, "a", (<-sender.told).Receipt)
}

func TestCarry_AnErrorReturnedThreeTimesDropsThatEventAlone(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a", "b")
	carrier := extension.NewCarrier(t, r.ext)
	dropped, next := sender.held[0], sender.held[1]
	r.guest.refusal = wittypes.ErrorFailed{Value: "cannot read it"}

	for range ceiling.FailuresInARow {
		carrier.Carry(t.Context(), dropped)
	}
	r.guest.refusal = nil
	carrier.Carry(t.Context(), next)

	require.Zero(t, sender.kept())
	require.Len(t, r.guest.called("on-event"), ceiling.FailuresInARow+1)
	stopped := r.ext.Registry.Health(demoID).Stopped
	require.Len(t, stopped, 1)
	require.Equal(t, "job.ended in /spaces/one #a", stopped[0].Name)
	require.Contains(t, stopped[0].Reason, "cannot read it")
}

type returnCase struct {
	name string
	lose func(t *testing.T, r *rig, carry func())
}

func (tt returnCase) check(t *testing.T) {
	r := carrying(t)
	r.turnOn(t)
	sender := newJobSender("a")
	extension.AddKeeper(t, r.ext, sender)
	errand, carrier := sender.held[0], extension.NewCarrier(t, r.ext)
	defer extension.DeliverInline(t, r.ext)()

	tt.lose(t, r, func() { carrier.Carry(t.Context(), errand) })

	require.Zero(t, sender.kept(), "nothing brought it back")
}

func whileOff(
	t *testing.T,
	r *rig,
	carry func(),
) {
	t.Helper()
	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
	carry()
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
}

func refusedThenRestarted(
	t *testing.T,
	r *rig,
	carry func(),
) {
	t.Helper()
	r.guest.refusal = wittypes.ErrorFailed{Value: "not yet"}
	carry()
	r.guest.refusal = nil
	r.ext.Power.Restart(demoID)
}

func refusedThenAnotherCallEndedWell(
	t *testing.T,
	r *rig,
	carry func(),
) {
	t.Helper()
	r.guest.refusal = wittypes.ErrorFailed{Value: "not yet"}
	carry()
	r.guest.refusal = nil
	require.NoError(t, r.callTimes(t, 1))
}

func duringAnUpdateThatWaits(
	t *testing.T,
	r *rig,
	carry func(),
) {
	t.Helper()
	require.NoError(t, extension.Exclusively(t, r.ext, demoID, func() error {
		carry()
		return nil
	}))
}

func duringAnUpdateThatFails(
	t *testing.T,
	r *rig,
	carry func(),
) {
	t.Helper()
	failed := errors.New("accept failed")
	require.ErrorIs(t, extension.Exclusively(t, r.ext, demoID, func() error {
		carry()
		return failed
	}), failed)
}

func refusedThenRevoked(
	t *testing.T,
	r *rig,
	carry func(),
) {
	t.Helper()
	r.guest.refusal = wittypes.ErrorFailed{Value: "not yet"}
	carry()
	r.guest.refusal = nil
	listed, err := r.ext.Grant.Grants(t.Context(), demoID)
	require.NoError(t, err)
	require.NoError(t, r.ext.Grant.Revoke(t.Context(), listed[0].ID(), decision()))
}

func TestCarry_EveryWayAnEventCanBeLeftHasASignalThatBringsItBack(t *testing.T) {
	tests := []returnCase{
		{name: "the extension was off", lose: whileOff},
		{name: "an update suspended it and then waited for a review", lose: duringAnUpdateThatWaits},
		{name: "an update suspended it and then failed", lose: duringAnUpdateThatFails},
		{name: "the handler returned an error and a grant was revoked", lose: refusedThenRevoked},
		{name: "the handler returned an error and a person restarted it", lose: refusedThenRestarted},
		{name: "the handler returned an error and another call ended well", lose: refusedThenAnotherCallEndedWell},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
