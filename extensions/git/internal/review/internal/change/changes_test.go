package change_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/render"
)

type operationCase struct {
	name        string
	act         func(r *rig) outcome
	wantInvalid bool
	wantBodies  []string
	wantStatus  discussion.Status
}

func (c operationCase) run(t *testing.T) {
	r := newRig(t)
	r.id = r.post(t, ownerOne, lineComment("root")).ID
	got := c.act(r)
	if c.wantInvalid {
		requireKind[fault.InvalidError](t, got.err)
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
		{name: "reply appends", act: reply, wantBodies: []string{"root", "fixed"}, wantStatus: discussion.StatusOpen},
		{name: "resolve", act: resolve, wantBodies: []string{"root"}, wantStatus: discussion.StatusResolved},
		{name: "resolve twice", act: resolvedFirst(resolve), wantInvalid: true},
		{name: "unresolve an open thread", act: unresolve, wantInvalid: true},
		{name: "unresolve a resolved thread", act: resolvedFirst(unresolve), wantBodies: []string{"root"}, wantStatus: discussion.StatusOpen},
		{name: "reply to a resolved thread keeps it resolved", act: resolvedFirst(reply), wantBodies: []string{"root", "fixed"}, wantStatus: discussion.StatusResolved},
		{name: "edit the root", act: edit("id-2", "edited"), wantBodies: []string{"edited"}, wantStatus: discussion.StatusOpen},
		{name: "edit to an empty body", act: edit("id-2", ""), wantInvalid: true},
		{name: "edit an unknown message", act: edit("nope", "x"), wantInvalid: true},
		{name: "delete the root message", act: drop("id-2"), wantInvalid: true},
		{name: "delete an unknown message", act: drop("nope"), wantInvalid: true},
		{name: "delete a reply", act: repliedFirst(drop("id-3")), wantBodies: []string{"root"}, wantStatus: discussion.StatusOpen},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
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

type outcome struct {
	thread discussion.Thread
	err    error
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

const ownerOne = "o1"

func lineComment(body string) discussion.PostInput {
	return discussion.PostInput{
		Comment:    userComment(body),
		FilePath:   "a.go",
		LineNumber: 3,
		Side:       discussion.SideRight,
	}
}

func requireKind[T error](
	t *testing.T,
	err error,
) {
	t.Helper()
	_ = requireAs[T](t, err)
}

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

func bodies(thread discussion.Thread) (out []string) {
	for _, message := range thread.Messages {
		out = append(out, message.Body)
	}
	return out
}

func outcomeOf(
	thread discussion.Thread,
	err error,
) outcome {
	return outcome{thread: thread, err: err}
}

func agentComment(body string) discussion.Comment {
	return discussion.Comment{Author: "claude", IsAgent: true, ProviderID: "claude", ChatID: "c1", Body: body}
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
	calls *call.Calls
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
