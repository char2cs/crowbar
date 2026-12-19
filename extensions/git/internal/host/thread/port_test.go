package thread_test

import (
	"reflect"
	"slices"
	"testing"

	threadfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/thread"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
)

func failureOf(
	t *testing.T,
	err error,
) problem.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return problem.AsError(err)
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	if got := failureOf(t, err).Kind; got != want {
		t.Fatalf("kind = %s, want %s (%v)", got, want, err)
	}
}

type createCase struct {
	name         string
	spec         state.Spec
	wantTitle    string
	wantProvider string
}

func (c createCase) run(t *testing.T) {
	writer, reader, _, _ := threadfake.NewPort(t.TempDir())
	id, err := writer.Create(c.spec)
	requireNoError(t, err)
	found, err := reader.Get(id)
	requireNoError(t, err)
	got := state.Thread{ID: found.ID, SpaceID: found.SpaceID, Title: found.Title, Provider: found.Provider, State: found.State}
	want := state.Thread{ID: id, SpaceID: "s1", Title: c.wantTitle, Provider: c.wantProvider, State: state.Pending}
	if got != want {
		t.Fatalf("thread = %+v, want %+v", got, want)
	}
}

func TestCreateThenGet(t *testing.T) {
	cases := []createCase{
		{name: "bare", spec: state.Spec{SpaceID: "s1", Folder: "wt:/b"}},
		{name: "prompt and provider", spec: state.Spec{SpaceID: "s1", Folder: "wt:/b", Prompt: text("hello"), Provider: text("claude")}, wantTitle: "hello", wantProvider: "claude"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestGetRefusesUnknownThreads(t *testing.T) {
	_, reader, _, _ := threadfake.NewPort(t.TempDir())
	_, err := reader.Get("thread-9")
	requireKind(t, err, problem.KindNotFound)
}

type listCase struct {
	name   string
	folder string
	want   []string
}

func (c listCase) run(t *testing.T) {
	_, reader, _, host := threadfake.NewPort(t.TempDir())
	host.Threads.Seed(domainthread.ThreadInfo{ID: "t1", SpaceID: "s1", State: "ready"}, "wt:/a")
	host.Threads.Seed(domainthread.ThreadInfo{ID: "t2", SpaceID: "s1", State: "ready"}, "wt:/b")
	listed, err := reader.List(c.folder)
	requireNoError(t, err)
	ids := make([]string, 0, len(listed))
	for _, listedThread := range listed {
		ids = append(ids, listedThread.ID)
	}
	if !slices.Equal(ids, c.want) {
		t.Fatalf("ids = %v, want %v", ids, c.want)
	}
}

func TestListReturnsTheFolderThreads(t *testing.T) {
	cases := []listCase{
		{name: "one thread", folder: "wt:/a", want: []string{"t1"}},
		{name: "empty folder", folder: "wt:/c", want: []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type moveCase struct {
	name          string
	id            string
	prepare       *string
	prepareValues *string
	want          problem.ErrorKind
}

func (c moveCase) run(t *testing.T) {
	_, _, mover, host := threadfake.NewPort(t.TempDir())
	host.Threads.Seed(domainthread.ThreadInfo{ID: "t1", SpaceID: "s1"}, "wt:/a")
	err := mover.Move(c.id, "wt:/b", c.prepare, c.prepareValues)
	if c.want != "" {
		requireKind(t, err, c.want)
		return
	}
	requireNoError(t, err)
	want := []domainthread.ThreadMove{{ID: c.id, Folder: "wt:/b", Prepare: c.prepare, PrepareValues: c.prepareValues}}
	if moves := host.Threads.Moves(); !reflect.DeepEqual(moves, want) {
		t.Fatalf("moves = %+v, want %+v", moves, want)
	}
}

func TestMove(t *testing.T) {
	cases := []moveCase{
		{name: "plain", id: "t1"},
		{name: "with prepare values", id: "t1", prepare: text("git.prepare"), prepareValues: text("{\"a\":1}")},
		{name: "unknown thread", id: "t9", want: problem.KindNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPostAndDelete(t *testing.T) {
	writer, reader, _, host := threadfake.NewPort(t.TempDir())
	host.Threads.Seed(domainthread.ThreadInfo{ID: "t1", SpaceID: "s1"}, "wt:/a")
	requireNoError(t, writer.Post("t1", "continue"))
	want := []domainthread.ThreadPost{{ID: "t1", Text: "continue"}}
	if posts := host.Threads.Posts(); !reflect.DeepEqual(posts, want) {
		t.Fatalf("posts = %+v", posts)
	}
	requireKind(t, writer.Post("t9", "x"), problem.KindNotFound)
	requireNoError(t, writer.Delete("t1"))
	requireKind(t, writer.Delete("t1"), problem.KindNotFound)
	_, err := reader.Get("t1")
	requireKind(t, err, problem.KindNotFound)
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

func text(value string) *string {
	return &value
}
