package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type failureCase struct {
	name  string
	fault fault.CallName
	call  func(r *rig) error
}

func (c failureCase) run(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(c.fault, fault.NewError(fault.KindFailed, "boom"), 1)
	r.id = posted.ID
	requireContains(t, c.call(r), "boom")
}

func TestStorageFailuresSurface(t *testing.T) {
	cases := []failureCase{
		{name: "list", fault: fault.CallStorageList, call: func(r *rig) error { return errOnly(r.service.List(ownerOne)) }},
		{name: "get while listing", fault: fault.CallStorageGet, call: func(r *rig) error { return errOnly(r.service.List(ownerOne)) }},
		{name: "set while posting", fault: fault.CallStorageSet, call: func(r *rig) error { return errOnly(r.service.Post(ownerOne, lineComment("x"))) }},
		{name: "get while replying", fault: fault.CallStorageGet, call: func(r *rig) error { return errOnly(r.service.Reply(ownerOne, r.id, userComment("x"))) }},
		{name: "delete", fault: fault.CallStorageDelete, call: func(r *rig) error { return r.service.DeleteThread(ownerOne, r.id) }},
		{name: "get while deleting", fault: fault.CallStorageGet, call: func(r *rig) error { return r.service.DeleteThread(ownerOne, r.id) }},
		{name: "get viewed", fault: fault.CallStorageGet, call: func(r *rig) error { return errOnly(r.service.Viewed(ownerOne)) }},
		{name: "set viewed", fault: fault.CallStorageSet, call: func(r *rig) error { return errOnly(r.service.MarkViewed(ownerOne, nil)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type corruptCase struct {
	name string
	key  string
	call func(r *rig) error
}

func (c corruptCase) run(t *testing.T) {
	r := newRig(t)
	_, err := r.host.Storage.Set(c.key, []byte("{"), nil)
	requireNoError(t, err)
	requireContains(t, c.call(r), "decode "+c.key)
}

func TestCorruptRecordsSurface(t *testing.T) {
	cases := []corruptCase{
		{name: "list", key: "review/o1/bad", call: func(r *rig) error { return errOnly(r.service.List(ownerOne)) }},
		{name: "reply", key: "review/o1/bad", call: func(r *rig) error { return errOnly(r.service.Reply(ownerOne, "bad", userComment("x"))) }},
		{name: "viewed", key: "review/o1/viewed", call: func(r *rig) error { return errOnly(r.service.Viewed(ownerOne)) }},
		{name: "mark viewed", key: "review/o1/viewed", call: func(r *rig) error { return errOnly(r.service.MarkViewed(ownerOne, nil)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestConflictRereadsAndReappliesSoNoReplyIsLost(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	key := "review/o1/" + posted.ID
	stored, _, err := r.host.Storage.Get(key)
	requireNoError(t, err)
	var concurrent review.Thread
	requireNoError(t, guest.DecodeJSON(stored.Value, &concurrent))
	concurrent.Messages = append(concurrent.Messages, review.Message{ID: "other", Body: "from another instance"})
	raced, err := guest.EncodeJSON(concurrent)
	requireNoError(t, err)
	r.host.Storage.RaceWrite(key, raced)
	thread, err := r.service.Reply(ownerOne, posted.ID, agentComment("mine"))
	requireNoError(t, err)
	requireEqual(t, bodies(thread), []string{"root", "from another instance", "mine"})
}

func TestPersistentConflictFailsAfterBoundedRetries(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := errOnly(r.service.Reply(ownerOne, posted.ID, userComment("x")))
	requireKind[review.ConflictError](t, err)
	requireContains(t, err, "review: modify review/o1/"+posted.ID)
}

func TestConflictOnDeleteRetries(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(fault.CallStorageDelete, fault.Conflict(1), 1)
	requireNoError(t, r.service.DeleteThread(ownerOne, posted.ID))
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []review.Thread{})
}

func TestPersistentConflictOnDeleteFails(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(fault.CallStorageDelete, fault.Conflict(1), 100)
	err := r.service.DeleteThread(ownerOne, posted.ID)
	requireKind[review.ConflictError](t, err)
	requireContains(t, err, "review: remove review/o1/"+posted.ID)
}
