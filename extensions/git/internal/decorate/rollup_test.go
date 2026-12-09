package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type rollupCase struct {
	name    string
	entries []decorate.Entry
	want    []fake.Decoration
}

func (tc rollupCase) run(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(tc.entries...), nil))
	requireEqual(t, r.badge("a"), tc.want)
}

func TestRefreshRollsUpTheHighestStatusToEveryAncestor(t *testing.T) {
	cases := []rollupCase{
		{
			name: "deleted outranks modified",
			entries: []decorate.Entry{
				{Path: "a/b/m", Kind: decorate.KindModified},
				{Path: "a/d", Kind: decorate.KindDeleted},
			},
			want: letter("D", "negative"),
		},
		{
			name: "modified outranks renamed added and untracked",
			entries: []decorate.Entry{
				{Path: "a/u", Kind: decorate.KindUntracked},
				{Path: "a/n", Kind: decorate.KindAdded},
				{Path: "a/r", Kind: decorate.KindRenamed},
				{Path: "a/m", Kind: decorate.KindModified},
			},
			want: letter("M", "warning"),
		},
		{
			name: "a conflict outranks a plain modification",
			entries: []decorate.Entry{
				{Path: "a/m", Kind: decorate.KindModified},
				{Path: "a/c", Kind: decorate.KindModified, Conflicted: true},
			},
			want: letter("M", "negative"),
		},
		{
			name:    "ignored paths are not rolled up",
			entries: []decorate.Entry{{Path: "a/i", Kind: decorate.KindIgnored}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshRollsUpThroughEveryLevelButNotTheRoot(t *testing.T) {
	r := newRig(t)
	entry := decorate.Entry{Path: "a/b/c/f", Kind: decorate.KindAdded}
	requireNoError(t, r.service.Refresh(checkout(entry), nil))
	for _, dir := range []string{"a", "a/b", "a/b/c"} {
		requireEqual(t, r.badge(dir), letter("A", "positive"))
	}
	requireEqual(t, len(r.badge("")), 0)
}

func TestRefreshBadgesAWhollyUntrackedDirectoryOnce(t *testing.T) {
	r := newRig(t)
	entry := decorate.Entry{Path: "new/", Kind: decorate.KindUntracked}
	requireNoError(t, r.service.Refresh(checkout(entry), nil))
	requireEqual(t, r.badge("new"), letter("U", "positive"))
	requireEqual(t, len(r.badge("new/inner")), 0)
}

func TestRefreshKeepsAReportedDirectoryOverItsRollUp(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(
		decorate.Entry{Path: "a/", Kind: decorate.KindUntracked},
		decorate.Entry{Path: "a/b/f", Kind: decorate.KindDeleted},
	), nil))
	requireEqual(t, r.badge("a"), letter("U", "positive"))
}
