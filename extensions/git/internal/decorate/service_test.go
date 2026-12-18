package decorate_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakeview "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

const (
	spaceID     = "space-1"
	folderID    = "folder-1"
	checkoutDir = "/work/repo"
	subtitleKey = "row.subtitle"
	badgesKey   = "row.badges"
	chipsKey    = "thread-header.chips"
)

type decorationsAdapter struct {
	decorations *decoration.Decorations
}

func (a decorationsAdapter) Set(
	target target.Target,
	surface string,
	items []view.Decoration,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		shown = append(shown, hostDecoration(item))
	}
	err := a.decorations.Set(hostTarget(target), surface, shown)
	var failure fault.Error
	if errors.As(err, &failure) && failure.Kind == fault.KindFull {
		return decorate.FullError{Target: target}
	}
	return err
}

func (a decorationsAdapter) Clear(
	target target.Target,
	surface string,
) error {
	return a.decorations.Clear(hostTarget(target), surface)
}

func hostTarget(target target.Target) fakeview.Target {
	return fakeview.Target{Kind: fakeview.TargetKind(target.Kind), ID: target.ID, Path: target.Path}
}

func hostDecoration(item view.Decoration) (shown decoration.Decoration) {
	if item.Subtitle != nil {
		shown.Subtitle = &fakeview.Subtitle{Segments: hostSegments(item.Subtitle.Segments), Priority: item.Subtitle.Priority}
	}
	if item.Badge != nil {
		shown.Badge = &decoration.Badge{Text: item.Badge.Text, Tone: string(item.Badge.Tone), Compact: item.Badge.Compact}
	}
	if item.Chip != nil {
		shown.Chip = &decoration.Chip{
			Icon:     item.Chip.Icon,
			Segments: hostSegments(item.Chip.Segments),
			Tooltip:  item.Chip.Tooltip,
			Action:   item.Chip.Action,
		}
	}
	return shown
}

func hostSegments(segments []view.Segment) (shown []fakeview.Segment) {
	for _, segment := range segments {
		shown = append(shown, fakeview.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
	}
	return shown
}

type marked struct {
	paths map[string][]string
}

func (m *marked) Badged(folder string) (
	paths []string,
	err error,
) {
	return m.paths[folder], nil
}

func (m *marked) Record(
	folder string,
	paths []string,
) error {
	m.paths[folder] = paths
	return nil
}

type rig struct {
	host    *fake.Host
	service *decorate.Service
}

func newRig(t *testing.T) *rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	service := decorate.New(decorate.Deps{
		Decorations: decorationsAdapter{decorations: host.Decorations},
		Settings:    host.Settings,
		Marked:      &marked{paths: map[string][]string{}},
	})
	return &rig{host: host, service: service}
}

func (r *rig) subtitle() []decoration.Decoration {
	return r.host.Decorations.Get(fakeview.Target{Kind: fakeview.TargetFolder, ID: folderID}, subtitleKey)
}

func (r *rig) badge(rel string) []decoration.Decoration {
	target := fakeview.Target{Kind: fakeview.TargetFile, ID: spaceID, Path: checkoutDir + "/" + rel}
	return r.host.Decorations.Get(target, badgesKey)
}

func (r *rig) chips(thread string) []decoration.Decoration {
	return r.host.Decorations.Get(fakeview.Target{Kind: fakeview.TargetThread, ID: thread}, chipsKey)
}

func checkout(entries ...mark.Entry) decoratecheckout.Checkout {
	return decoratecheckout.Checkout{Space: spaceID, Folder: folderID, Path: checkoutDir, Entries: entries}
}

func letter(
	text string,
	tone string,
) []decoration.Decoration {
	return []decoration.Decoration{{Badge: &decoration.Badge{Text: &text, Tone: tone}}}
}

func compactLetter(
	text string,
	tone string,
) []decoration.Decoration {
	return []decoration.Decoration{{Badge: &decoration.Badge{Text: &text, Tone: tone, Compact: true}}}
}

func dimmed() []decoration.Decoration {
	return []decoration.Decoration{{Badge: &decoration.Badge{Tone: "muted"}}}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRefreshSetsChipsOnEveryThread(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place = decoratecheckout.Place{Repo: "crowbar", Branch: "feat"}
	requireNoError(t, r.service.Refresh(c, []string{"t1", "t2"}))
	requireEqual(t, len(r.chips("t1")), 1)
	requireEqual(t, r.chips("t1"), r.chips("t2"))
}

func TestRefreshAttemptsEverySurfaceAndReportsEveryFailure(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	c := checkout(mark.Entry{Path: "a", Kind: mark.KindModified})
	c.Added = 1
	c.Place = decoratecheckout.Place{Repo: "crowbar", Branch: "feat"}
	if err := r.service.Refresh(c, []string{"t1"}); err == nil {
		t.Fatal("expected the failed subtitle push to be reported")
	}
	requireEqual(t, r.badge("a"), letter("M", "warning"))
	requireEqual(t, len(r.chips("t1")), 2)
}

type markCase struct {
	name  string
	entry mark.Entry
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
		{"modified", mark.Entry{Path: "f", Kind: mark.KindModified}, "M", "warning"},
		{"added", mark.Entry{Path: "f", Kind: mark.KindAdded}, "A", "positive"},
		{"untracked", mark.Entry{Path: "f", Kind: mark.KindUntracked}, "U", "positive"},
		{"deleted", mark.Entry{Path: "f", Kind: mark.KindDeleted}, "D", "negative"},
		{"conflicted", mark.Entry{Path: "f", Kind: mark.KindModified, Conflicted: true}, "M", "negative"},
		{"renamed", mark.Entry{Path: "f", Kind: mark.KindRenamed}, "R", "accent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshDimsIgnoredPathsWithATextlessMutedBadge(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(mark.Entry{Path: "node_modules/", Kind: mark.KindIgnored}), nil))
	requireEqual(t, r.badge("node_modules"), []decoration.Decoration{{Badge: &decoration.Badge{Tone: "muted"}}})
}

type rollupCase struct {
	name    string
	entries []mark.Entry
	want    []decoration.Decoration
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
			entries: []mark.Entry{
				{Path: "a/b/m", Kind: mark.KindModified},
				{Path: "a/d", Kind: mark.KindDeleted},
			},
			want: letter("D", "negative"),
		},
		{
			name: "modified outranks renamed added and untracked",
			entries: []mark.Entry{
				{Path: "a/u", Kind: mark.KindUntracked},
				{Path: "a/n", Kind: mark.KindAdded},
				{Path: "a/r", Kind: mark.KindRenamed},
				{Path: "a/m", Kind: mark.KindModified},
			},
			want: letter("M", "warning"),
		},
		{
			name: "a conflict outranks a plain modification",
			entries: []mark.Entry{
				{Path: "a/m", Kind: mark.KindModified},
				{Path: "a/c", Kind: mark.KindModified, Conflicted: true},
			},
			want: letter("M", "negative"),
		},
		{
			name:    "ignored paths are not rolled up",
			entries: []mark.Entry{{Path: "a/i", Kind: mark.KindIgnored}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshRollsUpThroughEveryLevelButNotTheRoot(t *testing.T) {
	r := newRig(t)
	entry := mark.Entry{Path: "a/b/c/f", Kind: mark.KindAdded}
	requireNoError(t, r.service.Refresh(checkout(entry), nil))
	for _, dir := range []string{"a", "a/b", "a/b/c"} {
		requireEqual(t, r.badge(dir), letter("A", "positive"))
	}
	requireEqual(t, len(r.badge("")), 0)
}

func TestRefreshBadgesAWhollyUntrackedDirectoryOnce(t *testing.T) {
	r := newRig(t)
	entry := mark.Entry{Path: "new/", Kind: mark.KindUntracked}
	requireNoError(t, r.service.Refresh(checkout(entry), nil))
	requireEqual(t, r.badge("new"), letter("U", "positive"))
	requireEqual(t, len(r.badge("new/inner")), 0)
}

func TestRefreshKeepsAReportedDirectoryOverItsRollUp(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Refresh(checkout(
		mark.Entry{Path: "a/", Kind: mark.KindUntracked},
		mark.Entry{Path: "a/b/f", Kind: mark.KindDeleted},
	), nil))
	requireEqual(t, r.badge("a"), letter("U", "positive"))
}
