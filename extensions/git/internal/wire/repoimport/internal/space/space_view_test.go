package space_test

import (
	"errors"
	"reflect"
	"testing"

	locale "github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"

	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
)

type spaceSource struct {
	spaces []hostspace.Space
}

func (s spaceSource) Get(id string) (
	space hostspace.Space,
	err error,
) {
	for _, candidate := range s.spaces {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return hostspace.Space{}, errBoom
}

func (s spaceSource) List() []hostspace.Space {
	return s.spaces
}

type getCase struct {
	name    string
	id      string
	want    locale.Space
	wantErr error
}

func checkGet(
	t *testing.T,
	tc getCase,
) {
	t.Helper()
	deps := wire.NewDeps(wire.Ports{Spaces: knownSpaces()})
	got, err := deps.Spaces.Get(tc.id)
	if got != tc.want || !errors.Is(err, tc.wantErr) {
		t.Fatalf("get = (%+v, %v), want (%+v, %v)", got, err, tc.want, tc.wantErr)
	}
}

func knownSpaces() spaceSource {
	return spaceSource{spaces: []hostspace.Space{
		{ID: "one", Name: "First", Root: "/one"},
		{ID: "two", Name: "Second", Root: "/two"},
	}}
}

func TestSpacesGet(t *testing.T) {
	cases := []getCase{
		{"known", "two", locale.Space{ID: "two", Name: "Second", Root: "/two"}, nil},
		{"unknown", "three", locale.Space{}, errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkGet(t, tc) })
	}
}

func TestSpacesList(t *testing.T) {
	deps := wire.NewDeps(wire.Ports{Spaces: knownSpaces()})
	want := []locale.Space{
		{ID: "one", Name: "First", Root: "/one"},
		{ID: "two", Name: "Second", Root: "/two"},
	}
	if got := deps.Spaces.List(); !reflect.DeepEqual(got, want) {
		t.Fatalf("list = %+v, want %+v", got, want)
	}
}

var errBoom = errors.New("boom")
