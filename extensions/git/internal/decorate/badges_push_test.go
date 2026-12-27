package decorate_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type settingsCase struct {
	name     string
	settings map[string]string
	modified []decoration.Decoration
}

func (tc settingsCase) run(t *testing.T) {
	r := newRig(t)
	for key, value := range tc.settings {
		r.host.Settings.Put(key, value)
	}
	c := checkout(
		mark.Entry{Path: "m", Kind: mark.KindModified},
		mark.Entry{Path: "i", Kind: mark.KindIgnored},
	)
	requireNoError(t, r.service.Refresh(c, nil))
	requireEqual(t, r.badge("m"), tc.modified)
	requireEqual(t, r.badge("i"), dimmed())
}

func TestRefreshHonoursTheTwoSettingsButAlwaysDimsIgnoredPaths(t *testing.T) {
	cases := []settingsCase{
		{"defaults", nil, letter("M", "warning")},
		{"file tree off", map[string]string{"git.showGitStatusInFileTree": "false"}, nil},
		{"compact on", map[string]string{"git.compactGitStatusBadges": "true"}, compactLetter("M", "warning")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshClearsTheBadgesOfFilesThatAreCleanAgain(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(
		mark.Entry{Path: "d/f", Kind: mark.KindModified},
		mark.Entry{Path: "keep", Kind: mark.KindAdded},
	), nil))
	requireNoError(t, r.service.Refresh(checkout(mark.Entry{Path: "keep", Kind: mark.KindAdded}), nil))
	requireEqual(t, len(r.badge("d/f")), 0)
	requireEqual(t, len(r.badge("d")), 0)
	requireEqual(t, r.badge("keep"), letter("A", "positive"))
}

func TestRefreshClearsStatusBadgesWhenTheFileTreeSettingTurnsOff(t *testing.T) {
	r := newRig(t)
	entries := []mark.Entry{{Path: "m", Kind: mark.KindModified}, {Path: "i", Kind: mark.KindIgnored}}
	requireNoError(t, r.service.Refresh(checkout(entries...), nil))
	r.host.Settings.Put("git.showGitStatusInFileTree", "false")
	requireNoError(t, r.service.Refresh(checkout(entries...), nil))
	requireEqual(t, len(r.badge("m")), 0)
	requireEqual(t, r.badge("i"), dimmed())
}

func TestRefreshDrawsAFileWithoutABadgeWhenTheStoreIsFull(t *testing.T) {
	r, _ := newCappedRig(t, 1)
	requireNoError(t, r.service.Refresh(checkout(modified("a", "b")...), nil))
	requireEqual(t, r.badge("a"), letter("M", "warning"))
	requireEqual(t, len(r.badge("b")), 0)
}

func TestRefreshReportsAFailedBadgePush(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	err := r.service.Refresh(checkout(mark.Entry{Path: "a", Kind: mark.KindModified}), nil)
	if err == nil {
		t.Fatal("expected the failed push to be reported")
	}
}

type capped struct {
	decorationsAdapter
	limit int
	sets  int
	held  map[string]bool
}

func (c *capped) Set(
	destination target.Target,
	surface string,
	items []view.Decoration,
) error {
	if destination.Kind != target.File {
		return c.decorationsAdapter.Set(destination, surface, items)
	}
	c.sets++
	if !c.held[destination.Path] && len(c.held) == c.limit {
		return decorate.FullError{Target: destination}
	}
	c.held[destination.Path] = true
	return c.decorationsAdapter.Set(destination, surface, items)
}

func (c *capped) Clear(
	destination target.Target,
	surface string,
) error {
	delete(c.held, destination.Path)
	return c.decorationsAdapter.Clear(destination, surface)
}

func newCappedRig(
	t *testing.T,
	limit int,
) (
	built *rig,
	store *capped,
) {
	t.Helper()
	host := fake.NewHost("/decoratehost")
	store = &capped{
		decorationsAdapter: decorationsAdapter{decorations: host.Decorations},
		limit:              limit,
		held:               map[string]bool{},
	}
	service := decorate.New(decorate.Deps{
		Decorations: store,
		Settings:    host.Settings,
		Marked:      &marked{paths: map[string][]string{}},
	})
	return &rig{host: host, service: service}, store
}

func modified(paths ...string) (entries []mark.Entry) {
	for _, path := range paths {
		entries = append(entries, mark.Entry{Path: path, Kind: mark.KindModified})
	}
	return entries
}

func TestRefreshGivesTheRoomOfStaleBadgesToNewOnes(t *testing.T) {
	r, _ := newCappedRig(t, 1)
	requireNoError(t, r.service.Refresh(checkout(modified("b")...), nil))
	requireNoError(t, r.service.Refresh(checkout(modified("a")...), nil))
	requireEqual(t, len(r.badge("b")), 0)
	requireEqual(t, r.badge("a"), letter("M", "warning"))
}

func TestRefreshSetsOnlyBadgedFilesOnceTheStoreIsFull(t *testing.T) {
	r, store := newCappedRig(t, 2)
	requireNoError(t, r.service.Refresh(checkout(modified("c", "d")...), nil))
	store.sets = 0
	changed := modified("a", "b", "c", "d", "e", "f")
	changed[2].Kind = mark.KindAdded
	requireNoError(t, r.service.Refresh(checkout(changed...), nil))
	requireEqual(t, store.sets, 3)
	requireEqual(t, r.badge("c"), letter("A", "positive"))
	requireEqual(t, r.badge("d"), letter("M", "warning"))
	requireEqual(t, len(r.badge("a")), 0)
}

func conflicted(paths ...string) (entries []mark.Entry) {
	for _, entry := range modified(paths...) {
		entry.Conflicted = true
		entries = append(entries, entry)
	}
	return entries
}

type conflictCase struct {
	name     string
	before   []mark.Entry
	after    []mark.Entry
	badged   []string
	unbadged []string
}

func (tc conflictCase) run(t *testing.T) {
	r, _ := newCappedRig(t, 2)
	requireNoError(t, r.service.Refresh(checkout(tc.before...), nil))
	requireNoError(t, r.service.Refresh(checkout(tc.after...), nil))
	for _, file := range tc.badged {
		requireEqual(t, len(r.badge(file)), 1)
	}
	for _, file := range tc.unbadged {
		requireEqual(t, len(r.badge(file)), 0)
	}
}

func TestRefreshBadgesConflictedFilesBeforeTheOthers(t *testing.T) {
	cases := []conflictCase{
		{
			name:     "on an empty store",
			after:    append(modified("a", "b"), conflicted("z")...),
			badged:   []string{"z", "a"},
			unbadged: []string{"b"},
		},
		{
			name:     "a new conflict takes the room of the last path",
			before:   modified("a", "b"),
			after:    append(modified("a", "b"), conflicted("z")...),
			badged:   []string{"z", "a"},
			unbadged: []string{"b"},
		},
		{
			name:     "an unchanged file that now conflicts",
			before:   modified("a", "b", "z"),
			after:    append(modified("a", "b"), conflicted("z")...),
			badged:   []string{"z", "a"},
			unbadged: []string{"b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshShowsTheFirstOfAMillionChangedFiles(t *testing.T) {
	board := mark.NewBoard(decorate.MostBadges)
	scan := porcelain.NewSnapshotScan(func(entry porcelain.Entry) {
		board.Add(mark.Entry{Path: entry.Path, Kind: mark.Kind(entry.Kind)})
	})
	for at := range 1000000 {
		record := fmt.Sprintf("1 .M N... 100644 100644 100644 a b group-%04d/file-%07d.go\x00", at/1000, at)
		if _, err := scan.Write([]byte(record)); err != nil {
			t.Fatal(err)
		}
	}
	r, store := newCappedRig(t, decorate.MostBadges)

	err := r.service.Refresh(decoratecheckout.Checkout{Space: spaceID, Folder: folderID, Path: checkoutDir, Marks: board}, nil)

	requireNoError(t, err)
	requireEqual(t, len(store.held), decorate.MostBadges)
	requireEqual(t, r.badge("group-0000"), letter("M", "warning"))
	requireEqual(t, r.badge("group-0000/file-0000000.go"), letter("M", "warning"))
}
