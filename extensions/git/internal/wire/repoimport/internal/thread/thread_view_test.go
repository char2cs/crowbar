package thread_test

import (
	"errors"
	"reflect"
	"testing"

	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
)

type threadSource struct {
	specs  []hostthread.Spec
	err    error
	listed []hostthread.Thread
}

func (s *threadSource) Create(spec hostthread.Spec) (
	id string,
	err error,
) {
	s.specs = append(s.specs, spec)
	return "thread-1", s.err
}

func (s *threadSource) List(folder string) (
	listed []hostthread.Thread,
	err error,
) {
	return s.listed, s.err
}

type createCase struct {
	name    string
	err     error
	wantErr error
}

func checkCreate(
	t *testing.T,
	tc createCase,
) {
	source := &threadSource{err: tc.err}
	deps := wire.NewDeps(wire.Ports{Threads: source})
	id, err := deps.Threads.Create("space-1", "repo:/work/app")
	if id != "thread-1" || !errors.Is(err, tc.wantErr) {
		t.Fatalf("create = (%q, %v), want (thread-1, %v)", id, err, tc.wantErr)
	}
	want := []hostthread.Spec{{SpaceID: "space-1", Folder: "repo:/work/app"}}
	if !reflect.DeepEqual(source.specs, want) {
		t.Fatalf("specs = %+v, want %+v", source.specs, want)
	}
}

func TestThreadsCreateInTheFolderOfTheSpace(t *testing.T) {
	cases := []createCase{
		{"created", nil, nil},
		{"host failure", errBoom, errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkCreate(t, tc) })
	}
}

type listCase struct {
	name    string
	err     error
	wantIDs []string
	wantErr error
}

func checkList(
	t *testing.T,
	tc listCase,
) {
	source := &threadSource{
		err:    tc.err,
		listed: []hostthread.Thread{{ID: "a"}, {ID: "b"}},
	}
	deps := wire.NewDeps(wire.Ports{Threads: source})
	ids, err := deps.Threads.List("repo:/work/app")
	if !errors.Is(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
	if tc.wantErr == nil && !reflect.DeepEqual(ids, tc.wantIDs) {
		t.Fatalf("ids = %v, want %v", ids, tc.wantIDs)
	}
}

func TestThreadsListTheIDsInTheFolder(t *testing.T) {
	cases := []listCase{
		{"listed", nil, []string{"a", "b"}, nil},
		{"host failure", errBoom, nil, errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkList(t, tc) })
	}
}

var errBoom = errors.New("boom")
