package event_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/event"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

func TestEventsEmit(t *testing.T) {
	faults := fault.NewFaults()
	events := event.NewEvents(faults)
	faults.Inject(fault.CallEventsEmit, fault.NewError(fault.KindFull, "outbox"), 1)
	expect.Kind(t, events.Emit("git.review-changed", "{}"), fault.KindFull)
	expect.NoError(t, events.Emit("git.review-changed", `{"worktree":"a"}`))
	expect.Equal(t, events.Emitted(), []event.Event{{Name: "git.review-changed", Payload: `{"worktree":"a"}`}})
}
