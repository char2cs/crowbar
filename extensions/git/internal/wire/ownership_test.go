package wire_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire"
)

type ownedBySpace struct {
	paths   map[string][]string
	failure error
}

func (o ownedBySpace) Worktrees(spaceID string) (
	paths []string,
	err error,
) {
	return o.paths[spaceID], o.failure
}

type ownershipCase struct {
	name    string
	space   string
	source  ownedBySpace
	want    []string
	wantErr error
}

func (tc ownershipCase) run(t *testing.T) {
	owned := wire.NewOwnership(func() invocation.Call { return invocation.Call{SpaceID: tc.space} }, tc.source)
	got, err := owned()
	if !errors.Is(err, tc.wantErr) || !slices.Equal(got, tc.want) {
		t.Fatalf("paths = %v, err = %v", got, err)
	}
}

func TestOwnershipFollowsTheCallsSpace(t *testing.T) {
	unreadable := errors.New("folders")
	source := ownedBySpace{paths: map[string][]string{"s1": {"/w"}}}
	cases := []ownershipCase{
		{name: "owning space", space: "s1", source: source, want: []string{"/w"}},
		{name: "another space", space: "s2", source: source},
		{name: "unreadable", space: "s1", source: ownedBySpace{failure: unreadable}, wantErr: unreadable},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
