package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type operationCase struct {
	name        string
	act         func(r *rig) outcome
	wantInvalid bool
	wantBodies  []string
	wantStatus  review.Status
}

func (c operationCase) run(t *testing.T) {
	r := newRig(t)
	r.id = r.post(t, ownerOne, lineComment("root")).ID
	got := c.act(r)
	if c.wantInvalid {
		requireKind[review.InvalidError](t, got.err)
		return
	}
	requireNoError(t, got.err)
	requireEqual(t, bodies(got.thread), c.wantBodies)
	requireEqual(t, got.thread.Status, c.wantStatus)
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, bodies(listed[0]), c.wantBodies)
	requireEqual(t, listed[0].Status, c.wantStatus)
}

func reply(r *rig) outcome {
	return outcomeOf(r.service.Reply(ownerOne, r.id, agentComment("fixed")))
}

func resolve(r *rig) outcome {
	return outcomeOf(r.service.Resolve(ownerOne, r.id))
}

func unresolve(r *rig) outcome {
	return outcomeOf(r.service.Unresolve(ownerOne, r.id))
}

func edit(
	messageID string,
	body string,
) func(r *rig) outcome {
	return func(r *rig) outcome {
		return outcomeOf(r.service.EditMessage(ownerOne, r.id, messageID, body))
	}
}

func drop(messageID string) func(r *rig) outcome {
	return func(r *rig) outcome {
		return outcomeOf(r.service.DeleteMessage(ownerOne, r.id, messageID))
	}
}

func resolvedFirst(act func(r *rig) outcome) func(r *rig) outcome {
	return func(r *rig) outcome {
		if first := resolve(r); first.err != nil {
			return first
		}
		return act(r)
	}
}

func repliedFirst(act func(r *rig) outcome) func(r *rig) outcome {
	return func(r *rig) outcome {
		if first := reply(r); first.err != nil {
			return first
		}
		return act(r)
	}
}

func TestThreadOperations(t *testing.T) {
	cases := []operationCase{
		{name: "reply appends", act: reply, wantBodies: []string{"root", "fixed"}, wantStatus: review.StatusOpen},
		{name: "resolve", act: resolve, wantBodies: []string{"root"}, wantStatus: review.StatusResolved},
		{name: "resolve twice", act: resolvedFirst(resolve), wantInvalid: true},
		{name: "unresolve an open thread", act: unresolve, wantInvalid: true},
		{name: "unresolve a resolved thread", act: resolvedFirst(unresolve), wantBodies: []string{"root"}, wantStatus: review.StatusOpen},
		{name: "reply to a resolved thread keeps it resolved", act: resolvedFirst(reply), wantBodies: []string{"root", "fixed"}, wantStatus: review.StatusResolved},
		{name: "edit the root", act: edit("id-2", "edited"), wantBodies: []string{"edited"}, wantStatus: review.StatusOpen},
		{name: "edit to an empty body", act: edit("id-2", ""), wantInvalid: true},
		{name: "edit an unknown message", act: edit("nope", "x"), wantInvalid: true},
		{name: "delete the root message", act: drop("id-2"), wantInvalid: true},
		{name: "delete an unknown message", act: drop("nope"), wantInvalid: true},
		{name: "delete a reply", act: repliedFirst(drop("id-3")), wantBodies: []string{"root"}, wantStatus: review.StatusOpen},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
