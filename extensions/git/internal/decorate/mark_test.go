package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type markCase struct {
	name  string
	entry decorate.Entry
	text  string
	tone  string
}

func (tc markCase) run(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(tc.entry), nil))
	requireEqual(t, r.badge("f"), letter(tc.text, tc.tone))
}

func TestRefreshBadgesEachReportedPathWithItsStatusTone(t *testing.T) {
	cases := []markCase{
		{"modified", decorate.Entry{Path: "f", Kind: decorate.KindModified}, "M", "warning"},
		{"added", decorate.Entry{Path: "f", Kind: decorate.KindAdded}, "A", "positive"},
		{"untracked", decorate.Entry{Path: "f", Kind: decorate.KindUntracked}, "U", "positive"},
		{"deleted", decorate.Entry{Path: "f", Kind: decorate.KindDeleted}, "D", "negative"},
		{"conflicted", decorate.Entry{Path: "f", Kind: decorate.KindModified, Conflicted: true}, "M", "negative"},
		{"renamed", decorate.Entry{Path: "f", Kind: decorate.KindRenamed}, "R", "accent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshDimsIgnoredPathsWithATextlessMutedBadge(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(decorate.Entry{Path: "node_modules/", Kind: decorate.KindIgnored}), nil))
	requireEqual(t, r.badge("node_modules"), []fake.Decoration{{Badge: &fake.Badge{Tone: "muted"}}})
}
