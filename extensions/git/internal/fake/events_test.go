package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestEventsEmit(t *testing.T) {
	faults := fake.NewFaults()
	events := fake.NewEvents(faults)
	faults.Inject(fake.CallEventsEmit, fake.NewError(fake.KindFull, "outbox"), 1)
	requireKind(t, events.Emit("git.review-changed", "{}"), fake.KindFull)
	requireNoError(t, events.Emit("git.review-changed", `{"worktree":"a"}`))
	requireEqual(t, events.Emitted(), []fake.Event{{Name: "git.review-changed", Payload: `{"worktree":"a"}`}})
}
