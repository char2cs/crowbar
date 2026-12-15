package repoimport_test

import (
	"errors"
	"reflect"
	"testing"

	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
)

type threadSource struct {
	specs []hostthread.Spec
	err   error
}

func (s *threadSource) Create(spec hostthread.Spec) (
	id string,
	err error,
) {
	s.specs = append(s.specs, spec)
	return "thread-1", s.err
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
