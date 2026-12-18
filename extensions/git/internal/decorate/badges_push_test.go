package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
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
	r := newRig(t)
	r.host.Faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFull, "cap"), 1)
	requireNoError(t, r.service.Refresh(checkout(
		mark.Entry{Path: "a", Kind: mark.KindModified},
		mark.Entry{Path: "b", Kind: mark.KindModified},
	), nil))
	requireEqual(t, len(r.badge("a")), 0)
	requireEqual(t, r.badge("b"), letter("M", "warning"))
}

func TestRefreshReportsAFailedBadgePush(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	err := r.service.Refresh(checkout(mark.Entry{Path: "a", Kind: mark.KindModified}), nil)
	if err == nil {
		t.Fatal("expected the failed push to be reported")
	}
}
