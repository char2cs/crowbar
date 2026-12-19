package render_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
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

func TestPendingRenderingOfSeveralThreads(t *testing.T) {
	r := newRig(t)
	rangeComment := discussion.PostInput{
		Comment:    userComment("line one\r\nline two\rline three"),
		FilePath:   "a.go",
		LineNumber: 4,
		StartLine:  2,
		EndLine:    4,
		Side:       discussion.SideLeft,
	}
	r.post(t, ownerOne, rangeComment)
	general := r.post(t, ownerOne, discussion.PostInput{Comment: discussion.Comment{IsAgent: true, Body: "agent note"}})
	r.openWaits(ownerOne, 1)
	_, err := r.service.Reply(ownerOne, general.ID, discussion.Comment{Body: strings.Repeat("é", 250)})
	requireNoError(t, err)
	want := "2 review threads need your attention. Reply to or resolve each one.\n" +
		"id  file:lines  side  state  messages\n" +
		"id-1  a.go:2-4  left  unresolved  1\n" +
		"    ana: line one\n      line two\n      line three\n" +
		"id  file:lines  side  state  messages\n" +
		"id-3  general comment  -  unresolved  2\n" +
		"     (agent): agent note\n" +
		"    user: " + strings.Repeat("é", 200) + "… [shortened; 50 characters not shown]\n"
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, completions[0].Result.Text, want)
}

func TestPendingRenderingOfOneThread(t *testing.T) {
	r := newRig(t)
	r.openWaits(ownerOne, 1)
	r.post(t, ownerOne, lineComment("hello"))
	want := "1 review thread needs your attention. Reply to or resolve each one.\n" +
		"id  file:lines  side  state  messages\n" +
		"id-1  a.go:3-3  right  unresolved  1\n" +
		"    ana: hello\n"
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, completions[0].Result.Text, want)
}

func TestShortMultibyteBodiesAreNotTruncated(t *testing.T) {
	r := newRig(t)
	r.openWaits(ownerOne, 1)
	body := strings.Repeat("é", 150)
	r.post(t, ownerOne, lineComment(body))
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, strings.Contains(completions[0].Result.Text, body+"\n"), true)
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

func userComment(body string) discussion.Comment {
	return discussion.Comment{Author: "ana", Body: body}
}

const ownerOne = "o1"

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

func lineComment(body string) discussion.PostInput {
	return discussion.PostInput{
		Comment:    userComment(body),
		FilePath:   "a.go",
		LineNumber: 3,
		Side:       discussion.SideRight,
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
