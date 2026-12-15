package diff_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

var errBase = errors.New("no base")

type fixedRefs struct {
	ref string
	err error
}

func (f fixedRefs) Base(guest.Call) (
	ref string,
	err error,
) {
	return f.ref, f.err
}

type fixedSides struct {
	texts side.Texts
	err   error
	got   [3]string
}

func (f *fixedSides) Read(
	_ string,
	ref string,
	path string,
	oldPath string,
) (
	texts side.Texts,
	err error,
) {
	f.got = [3]string{ref, path, oldPath}
	return f.texts, f.err
}

type actionCase struct {
	name   string
	action string
	values string
	bare   bool
	refs   func(base string) fixedRefs
	sides  *fixedSides
	want   string
	kind   guest.ErrorKind
}

func withBase(base string) fixedRefs {
	return fixedRefs{ref: base}
}

func (tc actionCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n2\n")
	repo.Write("a.txt", "a\nb\n")
	sides := tc.sides
	if sides == nil {
		sides = &fixedSides{}
	}
	refs := withBase
	if tc.refs != nil {
		refs = tc.refs
	}
	routes := diff.New(diff.NewExecGit(repo)).Actions(refs(base), sides)
	call := guest.Call{CWD: repo.Dir()}
	if tc.bare {
		call.CWD = ""
	}
	result, err := routes[tc.action](call, tc.values)
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if !strings.Contains(result.Value, tc.want) {
		t.Fatalf("value = %s, want it to contain %s", result.Value, tc.want)
	}
}

func requireKind(
	t *testing.T,
	err error,
	kind guest.ErrorKind,
) {
	var failure guest.Error
	if !errors.As(err, &failure) || failure.Kind != kind {
		t.Fatalf("error = %v, want kind %s", err, kind)
	}
}

func TestActionsRouteBothIDs(t *testing.T) {
	repo := fake.NewRepo(t)
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{}, &fixedSides{})
	got := make([]string, 0, len(routes))
	for id := range routes {
		got = append(got, id)
	}
	slices.Sort(got)
	if want := []string{diff.ActionDiff, diff.ActionLog}; !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}
