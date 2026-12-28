package extension_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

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
	r.ports.Folders.Lister = ownedFolders{folders: []folder.Folder{{ID: "folder-1", OwnerKey: "worktree-a", Path: "/spaces/one/a"}}}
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
	name string
	fail func(ctx context.Context, r *rig, call scope.ContextCall) error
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
		{name: "a signal", fail: signalFolder},
		{name: "an event", fail: tellFolder},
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
	stopped := []domainhealth.StoppedJob{{Name: "fs.changed in /spaces/one/big", Reason: "out of CPU time"}}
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
