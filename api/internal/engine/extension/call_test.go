package extension_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func inSpaceOne() shape.CallContext {
	return shape.CallContext{ContextScope: scope.ContextScope{SpaceID: spaceOne, SpaceRoot: "/spaces/one"}}
}

func TestCalls(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		export string
		run    func(t *testing.T, r *rig) error
	}{
		{"action", "action", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Action.Action(ctx, demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			require.Equal(t, "done", result.Value)
			return err
		}},
		{"prepare", "action", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Action.Prepare(ctx, demoID, "demo.prepare", event.UserOrigin(), inSpaceOne(), "{}")
			require.Equal(t, "done", result.Value)
			return err
		}},
		{"slot", "slot", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			items, err := r.ext.Dispatch.Slot(ctx, demoID, "new-thread.footer", []shape.CallContext{inSpaceOne()})
			require.Len(t, items, 1)
			return err
		}},
		{"tool", "mcp-call", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			result, err := r.ext.Tool.Tool(ctx, demoID, "demo_tool", "{}", "claude", inSpaceOne())
			require.Equal(t, "ok", result.Text)
			return err
		}},
		{"event", "on-event", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			return r.ext.Dispatch.Event(ctx, demoID, "evt-1", "thread.created", "{}", inSpaceOne())
		}},
		{"signal", "on-event", func(
			t *testing.T,
			r *rig,
		) error {
			t.Helper()
			return r.ext.Dispatch.Signal(ctx, demoID, "fs.changed", "folder-1", "{}", inSpaceOne())
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)

			require.NoError(t, tt.run(t, r))

			require.Len(t, r.guest.called(tt.export), 1)
		})
	}
}

func TestTwoSignalsAboutOneTargetAreBothDelivered(t *testing.T) {
	synctest.Test(t, signalWhileBusy)
}

func signalWhileBusy(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	busy := make(chan struct{})
	r.guest.during = func() { <-busy }
	var sending sync.WaitGroup
	for _, name := range []string{"fs.changed", "fs.changed", "timer:poll", "fs.changed"} {
		sending.Go(func() {
			assert.NoError(t, r.ext.Dispatch.Signal(t.Context(), demoID, name, "folder-1", "{}", inSpaceOne()))
		})
		synctest.Wait()
	}
	close(busy)
	sending.Wait()

	require.Equal(t, []any{"fs.changed", "fs.changed", "timer:poll"}, eventNames(r.guest.called("on-event")))
}

func TestCalls_Refusals(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		run     func(r *rig) error
		want    error
	}{
		{"an extension that is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, func(r *rig) error {
			_, err := r.ext.Action.Action(ctx, demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			return err
		}, fault.ErrUnavailable},
		{"a slot with no context", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, func(r *rig) error {
			_, err := r.ext.Dispatch.Slot(ctx, demoID, "new-thread.footer", nil)
			return err
		}, fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			require.ErrorIs(t, tt.run(r), tt.want)
		})
	}
}

func TestTool_PendingOutcomeWaitsForCompletion(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	r.turnOn(t)
	waitID := r.ext.Wait.Pending(demoID, 1<<40, []byte(`{"Text":"late"}`), "review")
	r.guest.outcome = wittypes.ToolOutcomePending{Value: waitID}
	completed, err := json.Marshal(wittypes.ToolResult{Text: "settled"})
	require.NoError(t, err)
	require.NoError(t, r.ext.Wait.Complete(demoID, waitID, completed))

	result, err := r.ext.Tool.Tool(ctx, demoID, "demo_tool", "{}", "claude", inSpaceOne())

	require.NoError(t, err)
	require.Equal(t, "settled", result.Text)
}

func TestContinuations(t *testing.T) {
	const patient = time.Hour
	tests := []struct {
		name    string
		settle  func(r *rig, waitID string) error
		wantErr error
	}{
		{"completes a parked call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Wait.Complete(demoID, waitID, []byte(`{}`))
		}, nil},
		{"fails a parked call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Wait.Fail(demoID, waitID, "gave up")
		}, nil},
		{"refuses to complete another extension's call", func(
			r *rig,
			waitID string,
		) error {
			return r.ext.Wait.Complete("other", waitID, []byte(`{}`))
		}, fault.ErrInvalid},
		{"refuses to fail an unknown call", func(
			r *rig,
			_ string,
		) error {
			return r.ext.Wait.Fail(demoID, "demo/w-999", "gave up")
		}, fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			waitID := r.ext.Wait.Pending(demoID, patient, []byte(`{}`), "review")

			require.ErrorIs(t, tt.settle(r, waitID), tt.wantErr)
		})
	}
}

func TestACrashIsCountedAndChangesNothingElse(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	told := len(r.signals.named(event.ExtensionChanged))

	for range ceiling.FailuresInARow * 2 {
		require.NoError(t, r.ext.Tool.Crash(t.Context(), demoID))
	}

	status, err := r.ext.Registry.Status(demoID)
	require.NoError(t, err)
	require.Equal(t, uint64(ceiling.FailuresInARow*2), status.Crashes)
	require.True(t, r.ext.Registry.On(demoID))
	require.Len(t, r.signals.named(event.ExtensionChanged), told)
	require.NoError(t, r.callTimes(t, 1))
}

var (
	_ structure.RenameExtensions = extension.Extension{}.Hook
	_ structure.RetryExtensions  = extension.Extension{}.Hook
	_ structure.MoveExtensions   = extension.Extension{}.View
	_ structure.ReadExtensions   = extension.Extension{}.View
	_ structure.CreateExtensions = extension.Extension{}.Registry
	_ structure.DueExtensions    = extension.Extension{}.Action
)

const owningContributions = `  slots: [new-thread.footer]
  folders: { owner: true, rename: demo.rename, icon: demo.icon, remove: demo.remove }
  handlers: [demo.rename, demo.icon, demo.remove]
  actions:
    - { id: demo.retry, surface: row, placement: hover, icon: arrow-clockwise, label: Retry, on: stated, retry: true }
    - { id: demo.discard, surface: row, placement: hover, icon: x, label: Discard, on: stated, hold: true }
`

func owning(
	manifest string,
) string {
	return strings.Replace(manifest, "  slots: [new-thread.footer]\n", owningContributions, 1)
}

func (r *rig) turnOnEdited(
	t *testing.T,
	edit func(manifest string) string,
) {
	t.Helper()
	_, _, err := r.ext.Package.Install(t.Context(), packageAt(t, demoVersion, edit))
	require.NoError(t, err)
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
}

type folderActionsCase struct {
	name     string
	edit     func(manifest string) string
	rename   string
	retry    string
	declared bool
	held     bool
}

func TestFolderActions(t *testing.T) {
	tests := []folderActionsCase{
		{name: "an owner declaring the folder actions", edit: owning, rename: "demo.rename", retry: "demo.retry", declared: true, held: true},
		{name: "an extension declaring none", edit: identity},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c folderActionsCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)

	rename, renames := r.ext.Hook.RenameAction(demoID)
	retry, retries := r.ext.Hook.RetryAction(demoID)

	assert.Equal(t, []string{c.rename, c.retry}, []string{rename, retry})
	assert.Equal(t, []bool{c.declared, c.declared}, []bool{renames, retries})
	assert.Equal(t, c.held, r.ext.Action.HeldAction(demoID, "demo.discard"))
	assert.False(t, r.ext.Action.HeldAction(demoID, "demo.retry"))
}

func TestSpaces(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
		want []courier.Errand
	}{
		{"an extension enabled while a space is open is activated for it", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.Space.SpaceOpened(spaceOne)
		}, activationsIn(spaceOne)},
		{"a closed space is not activated", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.Space.SpaceOpened(spaceOne)
			require.NoError(t, r.ext.Space.SpaceClosed(t.Context(), spaceOne))
		}, nil},
		{"only the spaces still open are activated", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.ext.Space.SpaceOpened(spaceOne)
			r.ext.Space.SpaceOpened(spaceTwo)
			require.NoError(t, r.ext.Space.SpaceClosed(t.Context(), spaceOne))
		}, activationsIn(spaceTwo)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)
			tt.run(t, r)
			errands := extension.RecordErrands(t, r.ext)

			require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

			require.Equal(t, tt.want, errands.Sent)
		})
	}
}

func TestTimersFollowTheOpenSpacesAndThreads(t *testing.T) {
	r := newRig(t)
	timers := extension.RecordSubjects(t, r.ext)

	r.ext.Space.SpaceOpened(spaceOne)
	r.ext.Space.ThreadOpened("thread-1")
	r.ext.Space.ThreadClosed("thread-1")
	require.NoError(t, r.ext.Space.SpaceClosed(t.Context(), spaceOne))

	require.Equal(t, []string{
		"open space=space-1 thread=",
		"open space= thread=thread-1",
		"close space= thread=thread-1",
		"close space=space-1 thread=",
	}, timers.Calls)
}

var _ reconcile.RemovedDecorations = extension.Extension{}.Target

type closeSpaceCase struct {
	name    string
	space   string
	invalid bool
}

func TestCloseSpace(t *testing.T) {
	tests := []closeSpaceCase{
		{name: "a space", space: spaceOne},
		{name: "an empty space id", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c closeSpaceCase) check(t *testing.T) {
	err := newRig(t).ext.Target.CloseSpace(t.Context(), c.space)

	if c.invalid {
		require.ErrorIs(t, err, fault.ErrInvalid)
		return
	}
	require.NoError(t, err)
}

type deleteTargetCase struct {
	name    string
	space   string
	kind    string
	id      string
	invalid bool
}

func TestDeleteTarget(t *testing.T) {
	tests := []deleteTargetCase{
		{name: "a folder target", space: spaceOne, kind: "folder", id: "folder-1"},
		{name: "a target without an id", space: spaceOne, kind: "folder", invalid: true},
		{name: "an unknown kind", space: spaceOne, kind: "banner", id: "folder-1", invalid: true},
		{name: "an empty space id", kind: "folder", id: "folder-1", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c deleteTargetCase) check(t *testing.T) {
	err := newRig(t).ext.Target.DeleteTarget(t.Context(), c.space, c.kind, c.id)

	if c.invalid {
		require.ErrorIs(t, err, fault.ErrInvalid)
		return
	}
	require.NoError(t, err)
}

func TestReads(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"the catalogue lists no interface when nothing is provided", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.Empty(t, r.ext.View.Catalogue().Interfaces)
		}},
		{"an extension without tools lists none", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.Empty(t, r.ext.Tool.Tools(demoID))
		}},
		{"a space without decorations has an empty snapshot", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			snapshot, err := r.ext.View.Decorations(ctx, spaceOne)

			require.NoError(t, err)
			require.Empty(t, snapshot.Entries)
		}},
		{"a folder without constraints has no rules", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			rules, err := r.ext.View.Constraints(ctx, demoID, "folder-1")

			require.NoError(t, err)
			require.Empty(t, rules)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

var _ extensionuse.Source = extension.Extension{}.Contribution

var _ extensionuse.Catalogues = extension.Extension{}.View

func TestContributionsListAnEnabledExtension(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	snapshot := r.ext.Contribution.Contributions()

	if assert.Len(t, snapshot.Entries, 1) {
		assert.Equal(t, "Demo", snapshot.Entries[0].Name)
	}
}

func TestContributionsListNothingWhenNothingIsEnabled(t *testing.T) {
	r := newRig(t)
	r.install(t)

	assert.Empty(t, r.ext.Contribution.Contributions().Entries)
}

func TestCallIn(t *testing.T) {
	tests := []struct {
		name     string
		space    string
		wantRoot string
	}{
		{"a space of the host", spaceOne, "/spaces/one"},
		{"another space of the host", spaceTwo, "/spaces/two"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, err := newRig(t).ext.Space.CallIn(t.Context(), tt.space)

			require.NoError(t, err)
			assert.Equal(t, tt.space, call.SpaceID)
			assert.Equal(t, tt.wantRoot, call.SpaceRoot)
		})
	}
}

func TestAdvance_CountsRevisionsPerSpace(t *testing.T) {
	r := newRig(t)

	first := r.ext.Target.Advance(spaceOne)
	second := r.ext.Target.Advance(spaceOne)
	other := r.ext.Target.Advance(spaceTwo)

	assert.Equal(t, []uint64{1, 2, 1}, []uint64{first, second, other})
}

const grantedEvent = "permission.granted"

type announced struct {
	event string
	name  string
	space string
	key   string
}

func announcements(
	t *testing.T,
	calls []guestCall,
) (
	held []announced,
) {
	t.Helper()
	for _, call := range calls {
		wired, ok := call.args[3].(wittypes.Context)
		require.True(t, ok)
		eventID, ok := call.args[0].(string)
		require.True(t, ok)
		name, ok := call.args[1].(string)
		require.True(t, ok)
		held = append(held, announced{
			event: eventID,
			name:  name,
			space: wired.SpaceId,
			key:   scope.Text(wired.IdempotencyKey),
		})
	}
	return held
}

type announceCase struct {
	name    string
	on      bool
	spaces  []string
	eventID string
	want    []announced
}

func TestAnnounce(t *testing.T) {
	tests := []announceCase{
		{name: "once per open space", on: true, spaces: []string{spaceOne, spaceTwo}, eventID: "evt-1", want: []announced{
			{event: "evt-1", name: grantedEvent, space: spaceOne, key: "evt-1/" + spaceOne},
			{event: "evt-1", name: grantedEvent, space: spaceTwo, key: "evt-1/" + spaceTwo},
		}},
		{name: "no key without an event id", on: true, spaces: []string{spaceOne}, want: []announced{
			{name: grantedEvent, space: spaceOne},
		}},
		{name: "no space is open", on: true, eventID: "evt-1"},
		{name: "the extension is off", spaces: []string{spaceOne}, eventID: "evt-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c announceCase) check(t *testing.T) {
	r := newRig(t)
	r.install(t)
	c.turnOn(t, r)
	for _, id := range c.spaces {
		r.ext.Space.SpaceOpened(id)
	}

	require.NoError(t, r.ext.Space.Announce(t.Context(), demoID, c.eventID, grantedEvent, "{}"))

	require.Equal(t, c.want, announcements(t, r.guest.called("on-event")))
}

func (c announceCase) turnOn(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	if c.on {
		require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	}
}

type unreadableSpaces struct {
	Set
}

func (s unreadableSpaces) Get(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if strings.HasPrefix(id, "gone") {
		return space.Space{}, fault.NotFound{What: id}
	}
	if strings.HasPrefix(id, "broken") {
		return space.Space{}, errors.New(id + " cannot be read")
	}
	return s.Set.Get(ctx, id)
}

func announceAcross(
	t *testing.T,
	opened ...string,
) (
	r *rig,
	err error,
) {
	t.Helper()
	r = newRig(t)
	r.ports.Spaces = unreadableSpaces{Set: Set{spaces: []space.Space{{ID: spaceOne, Root: "/spaces/one"}}}}
	r.restart(t, nil)
	r.turnOn(t)
	for _, id := range opened {
		r.ext.Space.SpaceOpened(id)
	}
	return r, r.ext.Space.Announce(t.Context(), demoID, "evt-1", grantedEvent, "{}")
}

func TestAnnounceReportsEverySpaceItCannotReach(t *testing.T) {
	r, err := announceAcross(t, "broken-1", "broken-2", spaceOne)

	require.ErrorContains(t, err, "broken-1")
	require.ErrorContains(t, err, "broken-2")
	require.Len(t, r.guest.called("on-event"), 1)
}

func TestAnnounceSkipsASpaceThatIsDeleted(t *testing.T) {
	r, err := announceAcross(t, "gone-1", spaceOne)

	require.NoError(t, err)
	require.Len(t, r.guest.called("on-event"), 1)
}

func TestADeadActionLapsesItsOperation(t *testing.T) {
	tests := []struct {
		name    string
		failure error
		want    problem.Problem
	}{
		{"a wall clock trap", &crash.Error{Action: "action", Cause: budget.ErrWallClock}, problem.Problem{Code: problem.Timeout, Message: "Demo could not finish this request: timed out"}},
		{"a plain trap", &crash.Error{Action: "action", Cause: errors.New("unreachable")}, problem.Problem{Code: problem.Internal, Message: "Demo could not finish this request: trapped"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.failure = tt.failure
			call := inSpaceOne()
			call.Operation = "op-1"

			_, err := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), call, "{}")

			require.ErrorIs(t, err, fault.ErrFailed)
			require.Equal(t, map[string]problem.Problem{"op-1": tt.want}, r.lease.reasons())
		})
	}
}

type deathCase struct {
	name    string
	failure error
	during  func()
	want    problem.Problem
}

func goPanic() {
	var none []int
	_ = none[len(none)]
}

func TestADeadCallIsToldWhyItDiedAndTheOthersGoOn(t *testing.T) {
	tests := []deathCase{
		{name: "a trap", failure: &crash.Error{Action: "action", Cause: errors.New("unreachable")}, want: problem.Problem{Code: problem.Internal, Message: "Demo could not finish this request: trapped"}},
		{name: "a wall clock stop", failure: &crash.Error{Action: "action", Cause: budget.ErrWallClock}, want: problem.Problem{Code: problem.Timeout, Message: "Demo could not finish this request: timed out"}},
		{name: "a go panic", during: goPanic, want: problem.Problem{Code: problem.Internal, Message: "Demo could not finish this request: trapped"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt deathCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.failure = tt.failure
	r.guest.during = tt.during
	dead, err := extension.StartLabelled(t.Context(), t, r.ext, demoID, "op-dead")
	require.NoError(t, err)
	idle, err := extension.StartLabelled(t.Context(), t, r.ext, demoID, "op-idle")
	require.NoError(t, err)
	call := inSpaceOne()
	call.Operation = dead

	_, err = r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), call, "{}")

	require.ErrorIs(t, err, fault.ErrFailed)
	require.Equal(t, map[string]problem.Problem{dead: tt.want}, r.lease.reasons())
	require.Empty(t, r.finish.reasonOf(dead))
	require.Empty(t, r.finish.reasonOf(idle))
}

type toolAnswer struct {
	result wittypes.ToolResult
	err    error
}

func callTool(
	ctx context.Context,
	r *rig,
	id domainextension.ID,
	provider string,
	key idempotency.Key,
) (
	answered chan toolAnswer,
) {
	answered = make(chan toolAnswer, 1)
	call := inSpaceOne()
	call.IdempotencyKey = key
	go func() {
		result, err := r.ext.Tool.Tool(ctx, id, "demo_tool", "{}", provider, call)
		answered <- toolAnswer{result: result, err: err}
	}()
	return answered
}

func done(
	text string,
) wittypes.ToolOutcome {
	return wittypes.ToolOutcomeDone{Value: wittypes.ToolResult{Text: text}}
}

func requireAnswered(
	t *testing.T,
	answered chan toolAnswer,
	text string,
) {
	t.Helper()
	held := <-answered
	require.NoError(t, held.err)
	require.Equal(t, text, held.result.Text)
}

func TestARepeatedToolCallRunsOnce(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.outcome = done("first")
	started, release := make(chan struct{}, 8), make(chan struct{})
	r.guest.within = func(context.Context) {
		started <- struct{}{}
		<-release
	}

	one := callTool(t.Context(), r, demoID, "claude", "session-1/1")
	<-started
	two := callTool(t.Context(), r, demoID, "claude", "session-1/1")
	close(release)

	requireAnswered(t, one, "first")
	requireAnswered(t, two, "first")
	r.guest.within = nil
	r.guest.outcome = done("second")
	repeat := <-callTool(t.Context(), r, demoID, "claude", "session-1/1")
	require.NoError(t, repeat.err)
	require.Equal(t, "first", repeat.result.Text)
	require.Len(t, r.guest.called("mcp-call"), 1)
}

type secondCall struct {
	name  string
	first idempotency.Key
	next  idempotency.Key
	other bool
}

func TestToolCallsThatAreNotRepeatsRun(t *testing.T) {
	tests := []secondCall{
		{name: "another key", first: "s/1", next: "s/2"},
		{name: "no key"},
		{name: "another extension with the same key", first: "s/1", next: "s/1", other: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func renamedToOther(
	manifest string,
) string {
	manifest = strings.Replace(manifest, "id: demo\nname: Demo\n", "id: other\nname: Other\n", 1)
	return strings.Replace(manifest, "emit: [demo.changed]", "emit: [other.changed]", 1)
}

func (tt secondCall) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	second := demoID
	if tt.other {
		second = "other"
		_, err := r.installAt(t, demoVersion, renamedToOther)
		require.NoError(t, err)
		require.NoError(t, r.ext.Power.Enable(t.Context(), second, registry.Decision{Client: "local"}))
	}
	require.NoError(t, (<-callTool(t.Context(), r, demoID, "claude", tt.first)).err)

	require.NoError(t, (<-callTool(t.Context(), r, second, "claude", tt.next)).err)

	require.Len(t, r.guest.called("mcp-call"), 2)
}

type parkedCall struct {
	name string
	end  func(t *testing.T, r *rig)
}

func turnDemoOff(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
}

func shutEngineDown(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Process.Shutdown(t.Context()))
}

func TestAParkedToolCallStillEnds(t *testing.T) {
	tests := []parkedCall{
		{name: "when the extension is turned off", end: turnDemoOff},
		{name: "when the engine shuts down", end: shutEngineDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt parkedCall) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	clock := newFakeClock()
	extension.UseContinuationClock(t, r.ext, clock)
	r.guest.outcome = wittypes.ToolOutcomePending{Value: r.ext.Wait.Pending(demoID, time.Hour, []byte(`{}`), "review")}
	answered := callTool(t.Context(), r, demoID, "claude", "s/1")
	clock.awaitArmed(t, time.Hour)

	tt.end(t, r)

	require.Error(t, (<-answered).err)
}

type waitCase struct {
	provider string
	armed    time.Duration
}

func TestAWaitIsCappedByWhatTheAgentDeclares(t *testing.T) {
	tests := []waitCase{
		{provider: "hermes", armed: 25 * time.Second},
		{provider: "added", armed: 10 * time.Second},
		{provider: "claude", armed: 50 * time.Second},
		{provider: "unknown", armed: 50 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.provider, tt.check)
	}
}

func (tt waitCase) check(t *testing.T) {
	r := newRig(t)
	r.limits.held = []tool.Limits{
		{ProviderID: "added", Wait: 10 * time.Second},
		{ProviderID: "claude"},
		{ProviderID: "hermes", Wait: 25 * time.Second},
	}
	r.turnOn(t)
	clock := newFakeClock()
	extension.UseContinuationClock(t, r.ext, clock)
	r.guest.outcome = wittypes.ToolOutcomePending{Value: r.ext.Wait.Pending(demoID, 50*time.Second, []byte(`{"Text":"late"}`), "review")}
	answered := callTool(t.Context(), r, demoID, tt.provider, "")

	require.Equal(t, tt.armed, clock.nextArmed(t))
	clock.advance(tt.armed)

	held := <-answered
	require.NoError(t, held.err)
	require.Equal(t, "late", held.result.Text)
}

func TestAPendingToolFailsWhenTheLimitsCannotBeRead(t *testing.T) {
	r := newRig(t)
	r.limits.err = errors.New("no descriptors")
	r.turnOn(t)
	r.guest.outcome = wittypes.ToolOutcomePending{Value: r.ext.Wait.Pending(demoID, 0, nil, "review")}

	_, err := r.ext.Tool.Tool(t.Context(), demoID, "demo_tool", "{}", "added", inSpaceOne())

	require.ErrorIs(t, err, r.limits.err)
}
