package review_test

import (
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/sides"

	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	record "github.com/char2cs/crowbar/extensions/git/internal/review/record"
	render "github.com/char2cs/crowbar/extensions/git/internal/review/render"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/review"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/call"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

func startTime() time.Time {
	return time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
}

type storeView struct {
	storage *storage.Storage
}

func (s storeView) Get(key string) (
	entry record.Entry,
	found bool,
	err error,
) {
	stored, found, err := s.storage.Get(key)
	return record.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (s storeView) List(prefix string) (
	keys []string,
	err error,
) {
	return s.storage.List(prefix)
}

func (s storeView) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	_, err := s.storage.Set(key, value, &ifRevision)
	return err
}

func (s storeView) Delete(
	key string,
	ifRevision uint64,
) error {
	return s.storage.Delete(key, &ifRevision)
}

type waitView struct {
	calls *call.Fake
}

func (w waitView) List(topic string) []string {
	return w.calls.List(topic)
}

func (w waitView) Complete(
	waitID string,
	value render.ToolResult,
) error {
	return w.calls.Complete(waitID, turn.ToolResult{Text: value.Text})
}

type avatarView struct{}

func (avatarView) DataURL(login string) (
	dataURL string,
	err error,
) {
	if login == "" {
		return "", errors.New("no login")
	}
	return "data:" + login, nil
}

type sequenceNames struct {
	drawn int
}

func (n *sequenceNames) Short() string {
	n.drawn++
	return "a" + strconv.Itoa(n.drawn) + "a" + "a"
}

const reviewOwner = "o1"

type rig struct {
	host    *fake.Host
	service review.Service
}

func newRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	deps := wire.NewDeps(wire.Ports{
		Reader:  storeView{storage: host.Storage},
		Writer:  storeView{storage: host.Storage},
		Events:  host.Events,
		Calls:   waitView{calls: host.Calls},
		Avatars: avatarView{},
		Clock:   host.Clock,
		Names:   &sequenceNames{},
		Files:   sides.None{},
	})
	return &rig{host: host, service: review.New(deps)}
}

func (r *rig) post(
	t *testing.T,
	body string,
) discussion.Thread {
	t.Helper()
	thread, err := r.service.Post(reviewOwner, discussion.PostInput{
		Comment:    discussion.Comment{Author: "ada", Body: body},
		FilePath:   "a.go",
		LineNumber: 3,
		Side:       discussion.SideRight,
	})
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return thread
}

type postCase struct {
	name string
	got  any
	want any
}

func (tc postCase) run(t *testing.T) {
	if !reflect.DeepEqual(tc.got, tc.want) {
		t.Fatalf("got %v, want %v", tc.got, tc.want)
	}
}

func TestPostMintsIDsAndStampsTimeFromThePorts(t *testing.T) {
	r := newRig(t)
	first := r.post(t, "one")
	second := r.post(t, "two")
	cases := []postCase{
		{"first id", first.ID, "a1aaa2aaa3aaa4aa"},
		{"second id", second.ID, "a9aaa10aaa11aaa12aa"},
		{"created", first.CreatedAt, startTime()},
		{"author avatar", first.Messages[0].AvatarURL, "data:ada"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPostPersistsThroughTheStoreAndAnnouncesThroughEvents(t *testing.T) {
	r := newRig(t)
	thread := r.post(t, "one")
	if _, found, err := r.host.Storage.Get("review/o1/" + thread.ID); err != nil || !found {
		t.Fatalf("stored thread: found=%v err=%v", found, err)
	}
	emitted := r.host.Events.Emitted()
	if len(emitted) != 1 || emitted[0].Name != "git.review-changed" {
		t.Fatalf("emitted = %+v", emitted)
	}
}

func TestPostWakesWaitsThroughCalls(t *testing.T) {
	r := newRig(t)
	wait := r.host.Calls.Pending(50000, turn.ToolResult{Text: "timeout"}, "o1")
	r.post(t, "needs an answer")
	completions := r.host.Calls.Completions()
	if len(completions) != 1 || completions[0].WaitID != wait {
		t.Fatalf("completions = %+v, want one for %s", completions, wait)
	}
}
