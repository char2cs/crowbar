package record_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domaincall "github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/render"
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
	requireKind[fault.NotFoundError](t, c.call(r))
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
	requireEqual(t, listedOne, []discussion.Thread{one})
	requireEqual(t, listedTwo, []discussion.Thread{two})
	requireKind[fault.NotFoundError](t, errOnly(r.service.Reply(ownerTwo, one.ID, userComment("x"))))
}

func TestThreadsLiveUnderTheOwnerKeyPath(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("one"))
	_, err := r.service.MarkViewed(ownerOne, []change.ViewedMark{{Path: "a.go", Signature: "1"}})
	requireNoError(t, err)
	keys, err := r.host.Storage.List("review/o1/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"review/o1/" + posted.ID, "review/o1/viewed"})
}

type rig struct {
	t       *testing.T
	id      string
	host    *fake.Host
	avatars *scriptedAvatars
	service *review.Service
}

func (r *rig) act(
	id string,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	r.t.Helper()
	handler, found := r.service.Actions()[id]
	if !found {
		r.t.Fatalf("no action %s", id)
	}
	return handler(invocation.Call{}, values)
}

func (r *rig) actValue(
	id string,
	values string,
) (value string) {
	r.t.Helper()
	result, err := r.act(id, values)
	requireNoError(r.t, err)
	return result.Value
}

func (r *rig) post(
	t *testing.T,
	owner string,
	in discussion.PostInput,
) discussion.Thread {
	t.Helper()
	thread, err := r.service.Post(owner, in)
	requireNoError(t, err)
	return thread
}

func (r *rig) openWaits(
	owner string,
	count int,
) (waits []string) {
	for range count {
		waits = append(waits, r.host.Calls.Pending(50000, turn.ToolResult{Text: "timeout"}, owner))
	}
	return waits
}

func newRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	avatars := &scriptedAvatars{urls: map[string]string{}, failing: map[string]bool{}}
	service := review.New(port.Deps{
		Reader:  storageAdapter{storage: host.Storage},
		Writer:  storageAdapter{storage: host.Storage},
		Events:  host.Events,
		Calls:   callsAdapter{calls: host.Calls},
		Avatars: avatars,
		Clock:   host.Clock,
		Minter:  &sequentialMinter{},
	})
	return &rig{t: t, host: host, avatars: avatars, service: service}
}

func requireKind[T error](
	t *testing.T,
	err error,
) {
	t.Helper()
	_ = requireAs[T](t, err)
}

func errOnly[T any](
	_ T,
	err error,
) error {
	return err
}

const ownerOne = "o1"

func userComment(body string) discussion.Comment {
	return discussion.Comment{Author: "ana", Body: body}
}

func lineComment(body string) discussion.PostInput {
	return discussion.PostInput{
		Comment:    userComment(body),
		FilePath:   "a.go",
		LineNumber: 3,
		Side:       discussion.SideRight,
	}
}

const ownerTwo = "o2"

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

type scriptedAvatars struct {
	urls     map[string]string
	failing  map[string]bool
	requests []string
}

func (a *scriptedAvatars) DataURL(login string) (
	dataURL string,
	err error,
) {
	a.requests = append(a.requests, login)
	if a.failing[login] {
		return "", errors.New("avatar unavailable")
	}
	return a.urls[login], nil
}

type storageAdapter struct {
	storage *domainstorage.Storage
}

func (a storageAdapter) Get(key string) (
	entry record.Entry,
	found bool,
	err error,
) {
	stored, found, err := a.storage.Get(key)
	return record.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (a storageAdapter) List(prefix string) (
	keys []string,
	err error,
) {
	return a.storage.List(prefix)
}

func (a storageAdapter) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	_, err := a.storage.Set(key, value, &ifRevision)
	return asConflict(err)
}

func (a storageAdapter) Delete(
	key string,
	ifRevision uint64,
) error {
	return asConflict(a.storage.Delete(key, &ifRevision))
}

type callsAdapter struct {
	calls *domaincall.Calls
}

func (a callsAdapter) List(topic string) []string {
	return a.calls.List(topic)
}

func (a callsAdapter) Complete(
	waitID string,
	value render.ToolResult,
) error {
	return a.calls.Complete(waitID, turn.ToolResult{Text: value.Text})
}

type sequentialMinter struct {
	issued int
}

func (m *sequentialMinter) Mint() string {
	m.issued++
	return fmt.Sprintf("id-%d", m.issued)
}

func requireAs[T error](
	t *testing.T,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("err = %v, want %T", err, target)
	}
	return target
}

func asConflict(err error) error {
	var failure domainfault.Error
	if !errors.As(err, &failure) {
		return err
	}
	if failure.Kind != domainfault.KindConflict {
		return err
	}
	return fault.ConflictError{Revision: failure.Revision}
}
