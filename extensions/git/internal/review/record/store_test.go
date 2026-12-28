package record_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type failureCase struct {
	name  string
	fault domainfault.CallName
	call  func(r *rig) error
}

func (c failureCase) run(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(c.fault, domainfault.NewError(domainfault.KindFailed, "boom"), 1)
	r.id = posted.ID
	requireContains(t, c.call(r), "boom")
}

func TestStorageFailuresSurface(t *testing.T) {
	cases := []failureCase{
		{name: "list", fault: domainfault.CallStorageList, call: func(r *rig) error { return errOnly(r.service.List(ownerOne)) }},
		{name: "get while listing", fault: domainfault.CallStorageGet, call: func(r *rig) error { return errOnly(r.service.List(ownerOne)) }},
		{name: "set while posting", fault: domainfault.CallStorageSet, call: func(r *rig) error { return errOnly(r.service.Post(ownerOne, lineComment("x"))) }},
		{name: "get while replying", fault: domainfault.CallStorageGet, call: func(r *rig) error { return errOnly(r.service.Reply(ownerOne, r.id, userComment("x"))) }},
		{name: "delete", fault: domainfault.CallStorageDelete, call: func(r *rig) error { return r.service.DeleteThread(ownerOne, r.id) }},
		{name: "get while deleting", fault: domainfault.CallStorageGet, call: func(r *rig) error { return r.service.DeleteThread(ownerOne, r.id) }},
		{name: "get viewed", fault: domainfault.CallStorageGet, call: func(r *rig) error { return errOnly(r.service.Viewed(ownerOne, "")) }},
		{name: "set viewed", fault: domainfault.CallStorageSet, call: func(r *rig) error {
			return r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}})
		}},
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
		{name: "viewed", key: "review/o1/viewed", call: func(r *rig) error { return errOnly(r.service.Viewed(ownerOne, "")) }},
		{name: "mark viewed", key: "review/o1/viewed", call: func(r *rig) error {
			return r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}})
		}},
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
	var concurrent discussion.Thread
	requireNoError(t, codec.DecodeJSON(stored.Value, &concurrent))
	concurrent.Messages = append(concurrent.Messages, discussion.Message{ID: "other", Body: "from another instance"})
	raced, err := codec.EncodeJSON(concurrent)
	requireNoError(t, err)
	r.host.Storage.RaceWrite(key, raced)
	thread, err := r.service.Reply(ownerOne, posted.ID, agentComment("mine"))
	requireNoError(t, err)
	requireEqual(t, bodies(thread), []string{"root", "from another instance", "mine"})
}

func TestPersistentConflictFailsAfterBoundedRetries(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(domainfault.CallStorageSet, domainfault.Conflict(9), 100)
	err := errOnly(r.service.Reply(ownerOne, posted.ID, userComment("x")))
	requireKind[fault.ConflictError](t, err)
	requireContains(t, err, "review: modify review/o1/"+posted.ID)
}

func TestConflictOnDeleteRetries(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(domainfault.CallStorageDelete, domainfault.Conflict(1), 1)
	requireNoError(t, r.service.DeleteThread(ownerOne, posted.ID))
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{})
}

func TestPersistentConflictOnDeleteFails(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(domainfault.CallStorageDelete, domainfault.Conflict(1), 100)
	err := r.service.DeleteThread(ownerOne, posted.ID)
	requireKind[fault.ConflictError](t, err)
	requireContains(t, err, "review: remove review/o1/"+posted.ID)
}

func requireContains(
	t *testing.T,
	err error,
	text string,
) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want it to contain %q", text)
	}
	if !strings.Contains(err.Error(), text) {
		t.Fatalf("err = %v, want it to contain %q", err, text)
	}
}

func agentComment(body string) discussion.Comment {
	return discussion.Comment{Author: "claude", IsAgent: true, ProviderID: "claude", ChatID: "c1", Body: body}
}

func bodies(thread discussion.Thread) (out []string) {
	for _, message := range thread.Messages {
		out = append(out, message.Body)
	}
	return out
}
