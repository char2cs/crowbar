package discussion_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/sides"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
	"github.com/char2cs/crowbar/extensions/git/internal/review/render"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/call"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

func TestThreadReportsWhetherItIsResolved(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	requireEqual(t, posted.IsResolved(), false)
	resolved, err := r.service.Resolve(ownerOne, posted.ID)
	requireNoError(t, err)
	requireEqual(t, resolved.IsResolved(), true)
	reopened, err := r.service.Unresolve(ownerOne, posted.ID)
	requireNoError(t, err)
	requireEqual(t, reopened.IsResolved(), false)
	requireEqual(t, reopened.Status, discussion.StatusOpen)
}

func newRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost("/reviewhost")
	avatars := &scriptedAvatars{urls: map[string]string{}, failing: map[string]bool{}}
	service := review.New(port.Deps{
		Reader:  storageAdapter{storage: host.Storage},
		Writer:  storageAdapter{storage: host.Storage},
		Events:  host.Events,
		Calls:   callsAdapter{calls: host.Calls},
		Avatars: avatars,
		Clock:   host.Clock,
		Minter:  &sequentialMinter{},
		Files:   sides.None{},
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

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type rig struct {
	t       *testing.T
	host    *fake.Host
	avatars *scriptedAvatars
	service review.Service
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
	calls *call.Fake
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

func userComment(body string) discussion.Comment {
	return discussion.Comment{Author: "ana", Body: body}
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
