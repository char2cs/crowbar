package review_test

import (
	"testing"

	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/review"
)

type fixedBase struct{}

func (fixedBase) Base(invocation.Call) (
	ref string,
	err error,
) {
	return "base", nil
}

type askedSides struct {
	dir string
	ref string
}

func (s *askedSides) Read(
	dir string,
	ref string,
	path string,
	oldPath string,
) (
	texts source.Texts,
	err error,
) {
	s.dir, s.ref = dir, ref
	return source.Texts{New: &path}, nil
}

func TestNewFilesReadsBothSidesWhereTheCallRuns(t *testing.T) {
	calls := appsession.New()
	sides := &askedSides{}
	files := wire.NewFiles(calls, fixedBase{}, sides)

	before, err := files.Opened()("a.go")
	if err != nil || before.New != nil {
		t.Fatalf("outside a folder: %+v %v", before, err)
	}
	calls.Enter(invocation.Call{CWD: "/work"})
	texts, err := files.Opened()("a.go")

	read := err == nil && texts.New != nil
	asked := sides.dir == "/work" && sides.ref == "base"
	if !read || !asked {
		t.Fatalf("got %+v %v at %q %q", texts, err, sides.dir, sides.ref)
	}
}
