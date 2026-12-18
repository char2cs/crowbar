package folder_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
)

func upsertAll(
	t *testing.T,
	folders *folder.Folders,
	specs ...folder.FolderSpec,
) {
	t.Helper()
	for _, spec := range specs {
		_, err := folders.Upsert(spec, nil)
		expect.NoError(t, err)
	}
}

type upsertCase struct {
	name         string
	seed         bool
	expectedRev  *uint64
	wantRev      uint64
	wantConflict uint64
}

func (c upsertCase) run(t *testing.T) {
	folders := expect.Folders(t)
	if c.seed {
		upsertAll(t, folders, expect.RepoSpec("s1", "repo:/a"))
	}
	folder, err := folders.Upsert(expect.RepoSpec("s1", "repo:/a"), c.expectedRev)
	if c.wantConflict != 0 {
		expect.Conflict(t, err, c.wantConflict)
		return
	}
	expect.NoError(t, err)
	expect.Equal(t, folder.Rev, c.wantRev)
	expect.Equal(t, folder.ID, "folder-1")
}

func TestFoldersUpsert(t *testing.T) {
	cases := []upsertCase{
		{name: "first upsert creates revision one", wantRev: 1},
		{name: "upsert at current revision bumps it", seed: true, expectedRev: expect.Revision(1), wantRev: 2},
		{name: "upsert requiring absence creates", expectedRev: expect.Revision(0), wantRev: 1},
		{name: "stale revision conflicts", seed: true, expectedRev: expect.Revision(4), wantConflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFoldersListIsPerSpaceAndOrdered(t *testing.T) {
	folders := expect.Folders(t)
	upsertAll(t, folders, expect.RepoSpec("s1", "b"), expect.RepoSpec("s2", "z"), expect.RepoSpec("s1", "a"))
	listed, err := folders.List("s1")
	expect.NoError(t, err)
	var keys []string
	for _, folder := range listed {
		keys = append(keys, folder.Spec.Key)
	}
	expect.Equal(t, keys, []string{"a", "b"})
}

func TestFoldersRemove(t *testing.T) {
	folders := expect.Folders(t)
	upsertAll(t, folders, expect.RepoSpec("s1", "a"))
	expect.NoError(t, folders.Remove("s1", "a"))
	_, found := folders.Find("s1", "a")
	expect.Equal(t, found, false)
	expect.Kind(t, folders.Remove("s1", "a"), fault.KindNotFound)
}

func TestFoldersAllocatePathNeverRepeats(t *testing.T) {
	root := t.TempDir()
	folders := folder.NewFolders(fault.NewFaults(), root)
	var paths []string
	for _, hint := range []string{"feat-x", "feat-x", "fix"} {
		path, err := folders.AllocatePath("s1", hint)
		expect.NoError(t, err)
		paths = append(paths, strings.TrimPrefix(path, root+"/"))
	}
	expect.Equal(t, paths, []string{"feat-x.1", "feat-x.2", "fix.1"})
	recorded := folders.Allocations()
	expect.Equal(t, len(recorded), 3)
	expect.Equal(t, recorded[1].Hint, "feat-x")
	expect.Equal(t, recorded[1].SpaceID, "s1")
}

func TestFoldersPutIconIsContentAddressed(t *testing.T) {
	folders := expect.Folders(t)
	first, err := folders.PutIcon([]byte("png"))
	expect.NoError(t, err)
	second, _ := folders.PutIcon([]byte("png"))
	other, _ := folders.PutIcon([]byte("jpg"))
	stored, found := folders.Icon(first)
	expect.Equal(t, first, second)
	expect.Equal(t, first == other, false)
	expect.Equal(t, strings.HasPrefix(first, "image:"), true)
	expect.Equal(t, found, true)
	expect.Equal(t, string(stored), "png")
}

func TestFoldersSetIgnorePatterns(t *testing.T) {
	folders := expect.Folders(t)
	expect.Kind(t, folders.SetIgnorePatterns("s1", "missing", []string{"*.o"}), fault.KindNotFound)
	upsertAll(t, folders, expect.RepoSpec("s1", "a"))
	expect.NoError(t, folders.SetIgnorePatterns("s1", "a", []string{"node_modules/", "*.log"}))
	expect.Equal(t, folders.IgnorePatterns("s1", "a"), []string{"node_modules/", "*.log"})
}

func TestFoldersInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	folders := folder.NewFolders(faults, t.TempDir())
	faults.Inject(fault.CallFoldersUpsert, fault.NewError(fault.KindFull, "quota"), 1)
	_, err := folders.Upsert(expect.RepoSpec("s1", "a"), nil)
	expect.Kind(t, err, fault.KindFull)
	_, found := folders.Find("s1", "a")
	expect.Equal(t, found, false)
}
