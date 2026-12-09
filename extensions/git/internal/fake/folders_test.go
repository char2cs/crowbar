package fake_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func repoSpec(
	space string,
	key string,
) fake.FolderSpec {
	return fake.FolderSpec{SpaceID: space, Key: key, Style: fake.Style{Label: key}, State: fake.FolderState{Phase: fake.PhaseReady}}
}

func newFolders(t *testing.T) *fake.Folders {
	t.Helper()
	return fake.NewFolders(fake.NewFaults(), t.TempDir())
}

func upsertAll(
	t *testing.T,
	folders *fake.Folders,
	specs ...fake.FolderSpec,
) {
	t.Helper()
	for _, spec := range specs {
		_, err := folders.Upsert(spec, nil)
		requireNoError(t, err)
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
	folders := newFolders(t)
	if c.seed {
		upsertAll(t, folders, repoSpec("s1", "repo:/a"))
	}
	folder, err := folders.Upsert(repoSpec("s1", "repo:/a"), c.expectedRev)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
	requireEqual(t, folder.Rev, c.wantRev)
	requireEqual(t, folder.ID, "folder-1")
}

func TestFoldersUpsert(t *testing.T) {
	cases := []upsertCase{
		{name: "first upsert creates revision one", wantRev: 1},
		{name: "upsert at current revision bumps it", seed: true, expectedRev: revision(1), wantRev: 2},
		{name: "upsert requiring absence creates", expectedRev: revision(0), wantRev: 1},
		{name: "stale revision conflicts", seed: true, expectedRev: revision(4), wantConflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFoldersListIsPerSpaceAndOrdered(t *testing.T) {
	folders := newFolders(t)
	upsertAll(t, folders, repoSpec("s1", "b"), repoSpec("s2", "z"), repoSpec("s1", "a"))
	listed, err := folders.List("s1")
	requireNoError(t, err)
	var keys []string
	for _, folder := range listed {
		keys = append(keys, folder.Spec.Key)
	}
	requireEqual(t, keys, []string{"a", "b"})
}

func TestFoldersRemove(t *testing.T) {
	folders := newFolders(t)
	upsertAll(t, folders, repoSpec("s1", "a"))
	requireNoError(t, folders.Remove("s1", "a"))
	_, found := folders.Find("s1", "a")
	requireEqual(t, found, false)
	requireKind(t, folders.Remove("s1", "a"), fake.KindNotFound)
}

func TestFoldersAllocatePathNeverRepeats(t *testing.T) {
	root := t.TempDir()
	folders := fake.NewFolders(fake.NewFaults(), root)
	var paths []string
	for _, hint := range []string{"feat-x", "feat-x", "fix"} {
		path, err := folders.AllocatePath("s1", hint)
		requireNoError(t, err)
		paths = append(paths, strings.TrimPrefix(path, root+"/"))
	}
	requireEqual(t, paths, []string{"feat-x.1", "feat-x.2", "fix.1"})
	recorded := folders.Allocations()
	requireEqual(t, len(recorded), 3)
	requireEqual(t, recorded[1].Hint, "feat-x")
	requireEqual(t, recorded[1].SpaceID, "s1")
}

func TestFoldersPutIconIsContentAddressed(t *testing.T) {
	folders := newFolders(t)
	first, err := folders.PutIcon([]byte("png"))
	requireNoError(t, err)
	second, _ := folders.PutIcon([]byte("png"))
	other, _ := folders.PutIcon([]byte("jpg"))
	stored, found := folders.Icon(first)
	requireEqual(t, first, second)
	requireEqual(t, first == other, false)
	requireEqual(t, strings.HasPrefix(first, "image:"), true)
	requireEqual(t, found, true)
	requireEqual(t, string(stored), "png")
}

func TestFoldersSetIgnorePatterns(t *testing.T) {
	folders := newFolders(t)
	requireKind(t, folders.SetIgnorePatterns("s1", "missing", []string{"*.o"}), fake.KindNotFound)
	upsertAll(t, folders, repoSpec("s1", "a"))
	requireNoError(t, folders.SetIgnorePatterns("s1", "a", []string{"node_modules/", "*.log"}))
	requireEqual(t, folders.IgnorePatterns("s1", "a"), []string{"node_modules/", "*.log"})
}

func TestFoldersInjectedFaults(t *testing.T) {
	faults := fake.NewFaults()
	folders := fake.NewFolders(faults, t.TempDir())
	faults.Inject(fake.CallFoldersUpsert, fake.NewError(fake.KindFull, "quota"), 1)
	_, err := folders.Upsert(repoSpec("s1", "a"), nil)
	requireKind(t, err, fake.KindFull)
	_, found := folders.Find("s1", "a")
	requireEqual(t, found, false)
}
