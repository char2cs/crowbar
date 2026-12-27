package eventhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	witevents "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/events"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const reviewSchema = `{"type":"object","required":["thread"],"properties":{"thread":{"type":"string"}},"additionalProperties":false}`

type fakeSchemas map[string]string

func (f fakeSchemas) Schema(
	_ extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	raw, declared := f[name]
	return json.RawMessage(raw), declared
}

func (f fakeSchemas) Takes(
	_ extension.ID,
	name string,
) bool {
	return name == "fs.changed"
}

type recordedErrands struct {
	sent []courier.Errand
}

func (r *recordedErrands) Send(
	errands ...courier.Errand,
) {
	r.sent = append(r.sent, errands...)
}

type recordedFacts struct {
	facts   []event.Fact
	txs     []any
	failure error
}

func (r *recordedFacts) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	r.facts = append(r.facts, fact)
	r.txs = append(r.txs, tx)
	return r.failure
}

type hostAtomic struct{}

func (hostAtomic) Atomically(
	_ context.Context,
	fn func(native any) error,
) error {
	return fn("host-tx")
}

type steppingClock struct{ now time.Time }

func (c *steppingClock) Now() time.Time { return c.now }

func newEvents(
	emitted *recordedFacts,
	clock scope.ContextClock,
) witevents.Host {
	return eventhost.New(owner, fakeSchemas{"git.review-changed": reviewSchema}, emitted, hostAtomic{}, &recordedErrands{}, clock)
}

func TestEventsEmit(t *testing.T) {
	tests := []struct {
		name    string
		open    func() context.Context
		event   string
		payload string
		want    wittypes.Error
		emitted int
	}{
		{name: "a declared event with a valid payload is emitted", open: callContext, event: "git.review-changed", payload: `{"thread":"t1"}`, emitted: 1},
		{name: "an undeclared event is refused", open: callContext, event: "git.nope", payload: `{}`, want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "event git.nope is not declared"}}},
		{name: "a payload that breaks the schema is invalid", open: callContext, event: "git.review-changed", payload: `{"thread":1}`, want: wittypes.ErrorInvalid{}},
		{name: "a payload that is not JSON is invalid", open: callContext, event: "git.review-changed", payload: `{`, want: wittypes.ErrorInvalid{}},
		{name: "outside a call it fails", open: context.Background, event: "git.review-changed", payload: `{"thread":"t1"}`, want: wittypes.ErrorFailed{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emitted := &recordedFacts{}

			result, err := newEvents(emitted, &steppingClock{now: epoch()}).Emit(tt.open(), tt.event, tt.payload)

			require.NoError(t, err)
			require.Len(t, emitted.facts, tt.emitted)
			require.Equal(t, tt.emitted == 0, result.Failed)
			require.IsType(t, tt.want, result.Err)
		})
	}
}

func TestEventsEmitStampsTheFact(t *testing.T) {
	emitted := &recordedFacts{}
	host := newEvents(emitted, &steppingClock{now: epoch()})

	for range 2 {
		_, err := host.Emit(callContext(), "git.review-changed", `{"thread":"t1"}`)
		require.NoError(t, err)
	}

	require.Len(t, emitted.facts, 2)
	require.NoError(t, uuid.Validate(emitted.facts[0].ID))
	require.NotEqual(t, emitted.facts[0].ID, emitted.facts[1].ID)
	stamped := emitted.facts[0]
	stamped.ID = ""
	require.Equal(t, event.Fact{
		Name:    "git.review-changed",
		Target:  "git",
		Space:   "space-1",
		Payload: json.RawMessage(`{"thread":"t1"}`),
		Trace:   "trace-1",
		Source:  "git",
	}, stamped)
}

func TestEventsEmitRefusesEngineNames(t *testing.T) {
	emitted := &recordedFacts{}
	host := eventhost.New("folder", fakeSchemas{"folder.deleted": `{"type":"object"}`}, emitted, hostAtomic{}, &recordedErrands{}, &steppingClock{now: epoch()})

	result, err := host.Emit(callContext(), "folder.deleted", `{}`)

	require.NoError(t, err)
	require.IsType(t, wittypes.ErrorDenied{}, result.Err)
	require.Empty(t, emitted.facts)
}

func TestEventsEmitSurfacesBusFailure(t *testing.T) {
	emitted := &recordedFacts{failure: errors.New("bus down")}

	result, err := newEvents(emitted, &steppingClock{now: epoch()}).Emit(callContext(), "git.review-changed", `{"thread":"t1"}`)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorFailed{Value: "bus down"}, result.Err)
}

func TestEventsEmitRunsInsideTheHostTransaction(t *testing.T) {
	emitted := &recordedFacts{}

	result, err := newEvents(emitted, &steppingClock{now: epoch()}).Emit(callContext(), "git.review-changed", `{"thread":"t"}`)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, []any{"host-tx"}, emitted.txs)
}

func TestEventsSpread(t *testing.T) {
	handedOver := []courier.Errand{
		{Extension: owner, Event: "fs.changed", SpaceID: "space-2", FolderKey: "repo:/a"},
		{Extension: owner, Event: "fs.changed", SpaceID: "space-2", FolderKey: "worktree:/a/b"},
	}
	tests := []struct {
		name  string
		open  func() context.Context
		event string
		want  wittypes.Error
		sent  []courier.Errand
	}{
		{name: "each folder gets the event on its own", open: callContext, event: "fs.changed", sent: handedOver},
		{name: "an event the extension does not take is refused", open: callContext, event: "migrate", want: wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: "event migrate is not declared"}}},
		{name: "outside a call it fails", open: context.Background, event: "fs.changed", want: wittypes.ErrorFailed{Value: "the call has no context"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errands := &recordedErrands{}
			host := eventhost.New(owner, fakeSchemas{}, &recordedFacts{}, hostAtomic{}, errands, &steppingClock{now: epoch()})

			result, err := host.Spread(tt.open(), tt.event, "space-2", []string{"repo:/a", "worktree:/a/b"})

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.sent, errands.sent)
		})
	}
}
