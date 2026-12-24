package ownership_test

import (
	"cmp"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	coverOwner extension.ID = "git"
	coverSpace string       = "space-1"
	userHome   string       = "/homes/user"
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
	return verdict.Denied{Denial: verdict.RequireApproval("git", string(capability))}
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
		{name: "granted on a space above the home", grants: reading(), root: "/homes", path: "/homes/other"},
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

type linkedHome struct {
	real   string
	linked string
	parent string
}

func linkedHomeIn(
	t *testing.T,
) (
	made linkedHome,
) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	made = linkedHome{
		real:   filepath.Join(root, "real", "crowbar"),
		linked: filepath.Join(root, "link"),
		parent: filepath.Join(root, "parent", "crowbar"),
	}
	require.NoError(t, os.MkdirAll(filepath.Join(made.real, "spaces"), 0o700))
	require.NoError(t, os.Mkdir(filepath.Join(root, "outside"), 0o700))
	require.NoError(t, os.Symlink(made.real, made.linked))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "parent")))
	require.NoError(t, os.Symlink(filepath.Join(root, "outside"), filepath.Join(made.real, "spaces", "swapped")))
	links := map[string]string{
		"dangling": filepath.Join(root, "outside", "later"),
		"relative": "../../outside/later",
		"chained":  "dangling",
		"inside":   "wt/later",
		"detour":   "swapped/../wt",
		"rewound":  "missing/../rewound",
	}
	for name, target := range links {
		require.NoError(t, os.Symlink(target, filepath.Join(made.real, "spaces", name)))
	}
	return made
}

func TestCoverOfAnAllocationUnderTheCrowbarHome(t *testing.T) {
	made := linkedHomeIn(t)
	tests := []struct {
		name      string
		home      string
		allocated string
		path      string
		want      bool
	}{
		{name: "plain home", home: made.real, allocated: made.real + "/spaces/wt", path: made.real + "/spaces/wt/a", want: true},
		{name: "home is a link", home: made.linked, allocated: made.linked + "/spaces/wt", path: made.linked + "/spaces/wt/a", want: true},
		{name: "asked by the resolved path", home: made.linked, allocated: made.linked + "/spaces/wt", path: made.real + "/spaces/wt", want: true},
		{name: "parent of the home is a link", home: made.parent, allocated: made.parent + "/spaces/wt", path: made.parent + "/spaces/wt/a", want: true},
		{name: "allocation swapped for a link outside", home: made.linked, allocated: made.linked + "/spaces/swapped", path: made.linked + "/spaces/swapped/a"},
		{name: "allocation swapped for a dangling link outside", home: made.linked, allocated: made.linked + "/spaces/dangling", path: made.linked + "/spaces/dangling/a"},
		{name: "a relative dangling link outside", home: made.real, allocated: made.real + "/spaces/relative", path: made.real + "/spaces/relative"},
		{name: "a chain of dangling links outside", home: made.real, allocated: made.real + "/spaces/chained", path: made.real + "/spaces/chained"},
		{name: "a dangling link stepping out of a linked directory", home: made.real, allocated: made.real + "/spaces/detour", path: made.real + "/spaces/detour"},
		{name: "a dangling link staying inside an allocation", home: made.real, allocated: made.real + "/spaces/wt", path: made.real + "/spaces/inside", want: true},
		{name: "sibling of the home sharing its name prefix", home: made.linked, allocated: made.linked + "-other/wt", path: made.real + "-other/wt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cover := ownership.NewCover(ownership.CoverPorts{
				Paths:       ownership.NewPaths(),
				Allocations: allocatedPaths{paths: []string{tt.allocated}},
				Grants:      heldGrants{},
				Spaces:      rootedSpaces{},
				Home:        userHome,
				CrowbarHome: tt.home,
			})

			got, err := cover.Covers(context.Background(), coverOwner, coverSpace, tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestCoverRefusesAPathItCannotResolve(t *testing.T) {
	made := linkedHomeIn(t)
	path := made.real + "/spaces/rewound"
	cover := coverWith(allocatedPaths{paths: []string{path}}, heldGrants{}, rootedSpaces{})

	got, err := cover.Covers(context.Background(), coverOwner, coverSpace, path)

	require.ErrorIs(t, err, fault.ErrFailed)
	require.False(t, got)
}

type countedPaths struct {
	folderport.FoldersPaths
	resolves *int
}

func (p countedPaths) EvalSymlinks(
	path string,
) (
	string,
	error,
) {
	*p.resolves++
	return p.FoldersPaths.EvalSymlinks(path)
}

func TestCoverFollowsADanglingLinkInOnePass(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	const depth = 400
	require.NoError(t, os.Symlink(strings.Repeat("m/", depth)+"z", filepath.Join(root, "deep")))
	resolves := 0
	cover := ownership.NewCover(ownership.CoverPorts{
		Paths:       countedPaths{FoldersPaths: ownership.NewPaths(), resolves: &resolves},
		Allocations: allocatedPaths{},
		Grants:      heldGrants{},
		Spaces:      rootedSpaces{},
		Home:        userHome,
		CrowbarHome: root,
	})

	_, err = cover.Covers(context.Background(), coverOwner, coverSpace, filepath.Join(root, "deep"))

	require.NoError(t, err)
	require.Less(t, resolves, 2*depth)
}

type appearingPaths struct {
	folderport.FoldersPaths
	appearing string
}

func (p appearingPaths) Readlink(
	path string,
) (
	string,
	error,
) {
	if path == p.appearing {
		return "", syscall.EINVAL
	}
	return p.FoldersPaths.Readlink(path)
}

func TestCoverAcceptsAPathCreatedWhileItResolves(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	path := filepath.Join(root, "appearing")
	cover := ownership.NewCover(ownership.CoverPorts{
		Paths:       appearingPaths{FoldersPaths: ownership.NewPaths(), appearing: path},
		Allocations: allocatedPaths{paths: []string{path}},
		Grants:      heldGrants{},
		Spaces:      rootedSpaces{},
		Home:        userHome,
		CrowbarHome: root,
	})

	got, err := cover.Covers(context.Background(), coverOwner, coverSpace, path)

	require.NoError(t, err)
	require.True(t, got)
}
