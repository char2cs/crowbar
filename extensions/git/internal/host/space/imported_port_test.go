package space_test

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type spaceResult = cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]

func tableOver(
	known []types.SpaceInfo,
	failure types.Error,
) space.Imports {
	return space.Imports{
		Release: handover.Free,
		Get: func(id string) spaceResult {
			index := slices.IndexFunc(known, func(info types.SpaceInfo) bool {
				return info.ID == id
			})
			if index < 0 {
				return cm.Err[spaceResult](failure)
			}
			return cm.OK[spaceResult](known[index])
		},
		List: func() cm.List[types.SpaceInfo] {
			return cm.ToList(known)
		},
	}
}

func sampleSpaces() []types.SpaceInfo {
	return []types.SpaceInfo{
		{ID: "s1", Name: "One", Root: "/work/one"},
		{ID: "s2", Name: "Two", Root: "/work/two"},
	}
}

type getCase struct {
	name    string
	id      string
	failure types.Error
	want    space.Space
	wantErr problem.Error
}

func (c getCase) run(t *testing.T) {
	opened, err := space.New(tableOver(sampleSpaces(), c.failure)).Get(c.id)
	if c.wantErr.Kind != "" {
		requireFailure(t, err, c.wantErr)
		return
	}
	if err != nil || opened != c.want {
		t.Fatalf("space = %+v, err = %v", opened, err)
	}
}

func requireFailure(
	t *testing.T,
	err error,
	want problem.Error,
) {
	t.Helper()
	if got := problem.AsError(err); err == nil || got != want {
		t.Fatalf("err = %v, want %+v", err, want)
	}
}

func TestGet(t *testing.T) {
	cases := []getCase{
		{name: "known", id: "s2", want: space.Space{ID: "s2", Name: "Two", Root: "/work/two"}},
		{name: "not found", id: "s9", failure: types.ErrorNotFound("no space s9"), wantErr: problem.Error{Kind: problem.KindNotFound, Message: "no space s9"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type listCase struct {
	name  string
	known []types.SpaceInfo
	want  []space.Space
}

func (c listCase) run(t *testing.T) {
	listed := space.New(tableOver(c.known, types.ErrorFull())).List()
	if !reflect.DeepEqual(listed, c.want) {
		t.Fatalf("listed = %+v, want %+v", listed, c.want)
	}
}

func TestList(t *testing.T) {
	cases := []listCase{
		{name: "none", want: []space.Space{}},
		{name: "several", known: sampleSpaces(), want: []space.Space{
			{ID: "s1", Name: "One", Root: "/work/one"},
			{ID: "s2", Name: "Two", Root: "/work/two"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestListReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	port := space.New(space.Imports{
		Release: freed.release,
		List: func() cm.List[types.SpaceInfo] {
			return cm.ToList([]types.SpaceInfo{{ID: handed("id"), Name: handed("name"), Root: handed("root")}})
		},
	})
	if got := port.List(); len(got) != 1 || got[0].Root != "root" {
		t.Fatalf("got %+v", got)
	}
	freed.requireOnce(t, 4)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
