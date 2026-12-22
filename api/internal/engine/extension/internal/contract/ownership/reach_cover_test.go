package ownership_test

import (
	"cmp"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	coverOwner extension.ID = "git"
	coverSpace string       = "space-1"
	userHome   string       = "/home/user"
)

type allocatedPaths struct {
	paths []string
	err   error
}

func (a allocatedPaths) Allocated(
	_ context.Context,
	_ extension.ID,
	spaceID string,
	path string,
) (
	bool,
	error,
) {
	return spaceID == coverSpace && slices.Contains(a.paths, path), a.err
}

type heldGrants struct {
	approved []registry.Capability
	err      error
}

func (g heldGrants) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	if g.err != nil {
		return g.err
	}
	if slices.Contains(g.approved, capability) {
		return nil
	}
	return verdict.Denied{Denial: verdict.RequireApproval(string(capability))}
}

type rootedSpaces struct {
	root string
	err  error
}

func (s rootedSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if id != coverSpace {
		return space.Space{}, s.err
	}
	return space.Space{ID: id, Root: s.root}, s.err
}

func (s rootedSpaces) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: coverSpace, Root: s.root}}, s.err
}

func coverWith(
	allocations allocatedPaths,
	grants heldGrants,
	spaces rootedSpaces,
) constraintport.ConstraintsCover {
	return ownership.NewCover(ownership.CoverPorts{
		Paths:       ownership.NewPaths(),
		Allocations: allocations,
		Grants:      grants,
		Spaces:      spaces,
		Home:        userHome,
	})
}

func reading() heldGrants {
	return heldGrants{approved: []registry.Capability{registry.FSReadCapability}}
}

func writing() heldGrants {
	return heldGrants{approved: []registry.Capability{registry.FSReadWriteCapability}}
}

func TestFolderCover(t *testing.T) {
	tests := []struct {
		name      string
		allocated []string
		grants    heldGrants
		root      string
		space     string
		path      string
		want      bool
	}{
		{name: "the allocated path itself", allocated: []string{"/work/wt"}, path: "/work/wt", want: true},
		{name: "a path inside an allocation", allocated: []string{"/work/wt"}, path: "/work/wt/src/a.go", want: true},
		{name: "a sibling of an allocation", allocated: []string{"/work/wt"}, path: "/work/wt2/a.go"},
		{name: "a parent of an allocation", allocated: []string{"/work/wt"}, path: "/work"},
		{name: "an allocation of another space", allocated: []string{"/work/wt"}, space: "space-2", path: "/work/wt"},
		{name: "neither allocated nor granted", root: "/work", path: "/work/wt"},
		{name: "granted inside the root", grants: reading(), root: "/work", path: "/work/wt", want: true},
		{name: "granted outside the root", grants: reading(), root: "/work", path: "/elsewhere"},
		{name: "granted on an unknown space", grants: reading(), root: "/work", space: "space-2", path: "/work/wt"},
		{name: "granted on a space at the home", grants: reading(), root: userHome, path: userHome + "/wt"},
		{name: "granted on a space at the filesystem root", grants: reading(), root: "/", path: "/work/wt"},
		{name: "granted on a space above the home", grants: reading(), root: "/home", path: "/home/other"},
		{name: "granted on a space below the home", grants: reading(), root: userHome + "/code", path: userHome + "/code/wt", want: true},
		{name: "allocated on a space at the home", allocated: []string{userHome + "/wt"}, root: userHome, path: userHome + "/wt", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cover := coverWith(allocatedPaths{paths: tt.allocated}, tt.grants, rootedSpaces{root: tt.root})

			got, err := cover.Covers(context.Background(), coverOwner, cmp.Or(tt.space, coverSpace), tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestCover_CoversPath(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Join(root, "space"), 0o700))
	require.NoError(t, os.Mkdir(filepath.Join(root, "outside"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(root, "outside"), filepath.Join(root, "space", "out")))
	require.NoError(t, os.Symlink(filepath.Join(root, "space"), filepath.Join(root, "linked")))
	spaced := filepath.Join(root, "space")
	tests := []struct {
		name   string
		grants heldGrants
		root   string
		path   string
		want   bool
	}{
		{name: "read grant inside a space", grants: reading(), root: spaced, path: filepath.Join(spaced, "repo"), want: true},
		{name: "read-write grant inside a space", grants: writing(), root: spaced, path: spaced, want: true},
		{name: "sibling directory sharing a name prefix", grants: reading(), root: spaced, path: spaced + "-other"},
		{name: "a path climbing out of its space", grants: reading(), root: spaced, path: spaced + "/../elsewhere"},
		{name: "a link leaving the space", grants: reading(), root: spaced, path: filepath.Join(spaced, "out", "a")},
		{name: "a linked space root", grants: reading(), root: filepath.Join(root, "linked"), path: filepath.Join(spaced, "a"), want: true},
		{name: "grant not approved", root: spaced, path: filepath.Join(spaced, "repo")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cover := coverWith(allocatedPaths{}, tt.grants, rootedSpaces{root: tt.root})

			got, err := cover.Covers(context.Background(), coverOwner, coverSpace, tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFolderCoverSurfacesAListFailure(t *testing.T) {
	boom := errors.New("store down")
	tests := []struct {
		name  string
		cover constraintport.ConstraintsCover
	}{
		{name: "allocations", cover: coverWith(allocatedPaths{err: boom}, reading(), rootedSpaces{root: "/work"})},
		{name: "grants", cover: coverWith(allocatedPaths{}, heldGrants{err: boom}, rootedSpaces{root: "/work"})},
		{name: "spaces", cover: coverWith(allocatedPaths{}, reading(), rootedSpaces{err: boom})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			covered, err := tt.cover.Covers(context.Background(), coverOwner, coverSpace, "/work/a")

			require.ErrorIs(t, err, boom)
			require.False(t, covered)
		})
	}
}

func TestCoverFollowsLinksOnBothSidesOfAnAllocation(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "real", "wt"), 0o700))
	require.NoError(t, os.Mkdir(filepath.Join(root, "outside"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "home")))
	require.NoError(t, os.Symlink(filepath.Join(root, "outside"), filepath.Join(root, "real", "wt", "out")))
	allocated := filepath.Join(root, "home", "wt")
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "the allocation made through a link", path: allocated, want: true},
		{name: "a path inside it", path: filepath.Join(allocated, "src", "a.go"), want: true},
		{name: "a link inside it leading outside", path: filepath.Join(allocated, "out", "a")},
		{name: "a sibling reached through the same link", path: filepath.Join(root, "home", "other")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cover := coverWith(allocatedPaths{paths: []string{allocated}}, heldGrants{}, rootedSpaces{})

			got, err := cover.Covers(context.Background(), coverOwner, coverSpace, tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
