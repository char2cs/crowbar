package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type namedCall struct {
	name string
	call func(r *rig) error
}

type unknownCase struct {
	name string
	id   string
	call func(r *rig) error
}

func (c unknownCase) run(t *testing.T) {
	r := newRig(t)
	r.id = c.id
	requireKind[review.NotFoundError](t, c.call(r))
}

func unknownThreadCalls() []namedCall {
	return []namedCall{
		{name: "reply", call: func(r *rig) error { return errOnly(r.service.Reply(ownerOne, r.id, userComment("x"))) }},
		{name: "resolve", call: func(r *rig) error { return errOnly(r.service.Resolve(ownerOne, r.id)) }},
		{name: "unresolve", call: func(r *rig) error { return errOnly(r.service.Unresolve(ownerOne, r.id)) }},
		{name: "edit message", call: func(r *rig) error { return errOnly(r.service.EditMessage(ownerOne, r.id, "m", "x")) }},
		{name: "delete message", call: func(r *rig) error { return errOnly(r.service.DeleteMessage(ownerOne, r.id, "m")) }},
		{name: "delete thread", call: func(r *rig) error { return r.service.DeleteThread(ownerOne, r.id) }},
	}
}

func unknownCases() (cases []unknownCase) {
	for _, id := range []string{"missing", "", "viewed", "a/b"} {
		for _, call := range unknownThreadCalls() {
			cases = append(cases, unknownCase{name: call.name + " " + id, id: id, call: call.call})
		}
	}
	return cases
}

func TestUnknownOrReservedThreadIDsAreNotFound(t *testing.T) {
	for _, tc := range unknownCases() {
		t.Run(tc.name, tc.run)
	}
}

func TestThreadsAreScopedToTheirOwner(t *testing.T) {
	r := newRig(t)
	one := r.post(t, ownerOne, lineComment("one"))
	r.post(t, "o1/nested", lineComment("nested"))
	two := r.post(t, ownerTwo, lineComment("two"))
	listedOne, err := r.service.List(ownerOne)
	requireNoError(t, err)
	listedTwo, err := r.service.List(ownerTwo)
	requireNoError(t, err)
	requireEqual(t, listedOne, []review.Thread{one})
	requireEqual(t, listedTwo, []review.Thread{two})
	requireKind[review.NotFoundError](t, errOnly(r.service.Reply(ownerTwo, one.ID, userComment("x"))))
}

func TestThreadsLiveUnderTheOwnerKeyPath(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("one"))
	_, err := r.service.MarkViewed(ownerOne, []review.ViewedMark{{Path: "a.go", Signature: "1"}})
	requireNoError(t, err)
	keys, err := r.host.Storage.List("review/o1/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"review/o1/" + posted.ID, "review/o1/viewed"})
}
