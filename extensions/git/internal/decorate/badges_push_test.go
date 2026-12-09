package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type settingsCase struct {
	name     string
	settings map[string]string
	modified []fake.Decoration
}

func (tc settingsCase) run(t *testing.T) {
	r := newRig(t)
	for key, value := range tc.settings {
		r.host.Settings.Put(key, value)
	}
	c := checkout(
		decorate.Entry{Path: "m", Kind: decorate.KindModified},
		decorate.Entry{Path: "i", Kind: decorate.KindIgnored},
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
		decorate.Entry{Path: "d/f", Kind: decorate.KindModified},
		decorate.Entry{Path: "keep", Kind: decorate.KindAdded},
	), nil))
	requireNoError(t, r.service.Refresh(checkout(decorate.Entry{Path: "keep", Kind: decorate.KindAdded}), nil))
	requireEqual(t, len(r.badge("d/f")), 0)
	requireEqual(t, len(r.badge("d")), 0)
	requireEqual(t, r.badge("keep"), letter("A", "positive"))
}

func TestRefreshClearsStatusBadgesWhenTheFileTreeSettingTurnsOff(t *testing.T) {
	r := newRig(t)
	entries := []decorate.Entry{{Path: "m", Kind: decorate.KindModified}, {Path: "i", Kind: decorate.KindIgnored}}
	requireNoError(t, r.service.Refresh(checkout(entries...), nil))
	r.host.Settings.Put("git.showGitStatusInFileTree", "false")
	requireNoError(t, r.service.Refresh(checkout(entries...), nil))
	requireEqual(t, len(r.badge("m")), 0)
	requireEqual(t, r.badge("i"), dimmed())
}

func TestRefreshDrawsAFileWithoutABadgeWhenTheStoreIsFull(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFull, "cap"), 1)
	requireNoError(t, r.service.Refresh(checkout(
		decorate.Entry{Path: "a", Kind: decorate.KindModified},
		decorate.Entry{Path: "b", Kind: decorate.KindModified},
	), nil))
	requireEqual(t, len(r.badge("a")), 0)
	requireEqual(t, r.badge("b"), letter("M", "warning"))
}

func TestRefreshReportsAFailedBadgePush(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFailed, "boom"), 1)
	err := r.service.Refresh(checkout(decorate.Entry{Path: "a", Kind: decorate.KindModified}), nil)
	if err == nil {
		t.Fatal("expected the failed push to be reported")
	}
}
