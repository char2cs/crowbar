package thread_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type threadSource struct {
	listed  map[string][]hostthread.Thread
	deleted []string
	err     error
}

func (s *threadSource) List(folder string) (
	listed []hostthread.Thread,
	err error,
) {
	return s.listed[folder], s.err
}

func (s *threadSource) Delete(id string) error {
	s.deleted = append(s.deleted, id)
	return s.err
}

type listCase struct {
	name   string
	source *threadSource
	want   []discard.Thread
	failed bool
}

func checkList(
	t *testing.T,
	tc listCase,
) {
	deps := wire.NewDeps(wire.Ports{Threads: tc.source})
	got, err := deps.Threads.List("f")
	if (err != nil) != tc.failed || !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("list = (%+v, %v), want (%+v, failed %v)", got, err, tc.want, tc.failed)
	}
}

func TestThreadsListWhichOnesAreRunning(t *testing.T) {
	running := map[string][]hostthread.Thread{"f": {
		{ID: "a", State: hostthread.StateRunning},
		{ID: "b", State: hostthread.StateReady},
	}}
	cases := []listCase{
		{"states map to running", &threadSource{listed: running}, []discard.Thread{{ID: "a", Running: true}, {ID: "b"}}, false},
		{"empty folder", &threadSource{}, nil, false},
		{"host failure", &threadSource{err: errBoom}, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkList(t, tc) })
	}
}

type deleteCase struct {
	name string
	err  error
}

func checkDelete(
	t *testing.T,
	tc deleteCase,
) {
	source := &threadSource{err: tc.err}
	deps := wire.NewDeps(wire.Ports{Threads: source})
	if err := deps.Threads.Delete("t-1"); !errors.Is(err, tc.err) {
		t.Fatalf("delete err = %v, want %v", err, tc.err)
	}
	if !reflect.DeepEqual(source.deleted, []string{"t-1"}) {
		t.Fatalf("deleted = %v", source.deleted)
	}
}

func TestThreadsDeleteThroughTheHost(t *testing.T) {
	cases := []deleteCase{
		{"deleted", nil},
		{"host failure", errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkDelete(t, tc) })
	}
}

var errBoom = errors.New("boom")
