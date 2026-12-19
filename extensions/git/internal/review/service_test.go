package review_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/render"
)

const (
	ownerOne = "o1"
	ownerTwo = "o2"
)

type storageAdapter struct {
	storage *storage.Storage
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

func asConflict(err error) error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return err
	}
	if failure.Kind != fakefault.KindConflict {
		return err
	}
	return fault.ConflictError{Revision: failure.Revision}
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

type sequentialMinter struct {
	issued int
}

func (m *sequentialMinter) Mint() string {
	m.issued++
	return fmt.Sprintf("id-%d", m.issued)
}

type rig struct {
	t       *testing.T
	id      string
	host    *fake.Host
	avatars *scriptedAvatars
	service *review.Service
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

func requireKind[T error](
	t *testing.T,
	err error,
) {
	t.Helper()
	_ = requireAs[T](t, err)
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

func errOnly[T any](
	_ T,
	err error,
) error {
	return err
}

func userComment(body string) discussion.Comment {
	return discussion.Comment{Author: "ana", Body: body}
}

func agentComment(body string) discussion.Comment {
	return discussion.Comment{Author: "claude", IsAgent: true, ProviderID: "claude", ChatID: "c1", Body: body}
}

func lineComment(body string) discussion.PostInput {
	return discussion.PostInput{
		Comment:    userComment(body),
		FilePath:   "a.go",
		LineNumber: 3,
		Side:       discussion.SideRight,
	}
}

func bodies(thread discussion.Thread) (out []string) {
	for _, message := range thread.Messages {
		out = append(out, message.Body)
	}
	return out
}

type ownerlessCase struct {
	name string
	call func(r *rig) error
}

func (c ownerlessCase) run(t *testing.T) {
	r := newRig(t)
	requireKind[fault.InvalidError](t, c.call(r))
}

func TestOperationsWithoutAnOwnerKeyAreInvalid(t *testing.T) {
	cases := []ownerlessCase{
		{name: "post", call: func(r *rig) error { return errOnly(r.service.Post("", lineComment("hi"))) }},
		{name: "list", call: func(r *rig) error { return errOnly(r.service.List("")) }},
		{name: "reply", call: func(r *rig) error { return errOnly(r.service.Reply("", "id-1", userComment("x"))) }},
		{name: "delete thread", call: func(r *rig) error { return r.service.DeleteThread("", "id-1") }},
		{name: "mark viewed", call: func(r *rig) error { return errOnly(r.service.MarkViewed("", nil)) }},
		{name: "clear viewed", call: func(r *rig) error { return errOnly(r.service.ClearViewed("", nil)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPostStoresAnOpenThreadWithItsRootMessage(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, discussion.PostInput{
		Comment:    agentComment("finding"),
		FilePath:   "a.go",
		LineNumber: 5,
		StartLine:  2,
		EndLine:    5,
		Side:       discussion.SideLeft,
	})
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{posted})
	requireEqual(t, posted.Status, discussion.StatusOpen)
	requireEqual(t, posted.Side, discussion.SideLeft)
	requireEqual(t, posted.Messages[0].ProviderID, "claude")
	requireEqual(t, posted.Messages[0].ChatID, "c1")
	requireEqual(t, posted.Messages[0].IsAgent, true)
}

func TestDeleteThread(t *testing.T) {
	r := newRig(t)
	first := r.post(t, ownerOne, lineComment("one"))
	second := r.post(t, ownerOne, lineComment("two"))
	requireNoError(t, r.service.DeleteThread(ownerOne, first.ID))
	listed, err := r.service.List(ownerOne)
	requireNoError(t, err)
	requireEqual(t, listed, []discussion.Thread{second})
	requireKind[fault.NotFoundError](t, r.service.DeleteThread(ownerOne, first.ID))
}

type outcome struct {
	thread discussion.Thread
	err    error
}

func outcomeOf(
	thread discussion.Thread,
	err error,
) outcome {
	return outcome{thread: thread, err: err}
}
