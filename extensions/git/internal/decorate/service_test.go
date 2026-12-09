package decorate_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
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
	decorations *fake.Decorations
}

func (a decorationsAdapter) Set(
	target decorate.Target,
	surface string,
	items []decorate.Decoration,
) error {
	var shown []fake.Decoration
	for _, item := range items {
		shown = append(shown, hostDecoration(item))
	}
	err := a.decorations.Set(hostTarget(target), surface, shown)
	var failure fake.Error
	if errors.As(err, &failure) && failure.Kind == fake.KindFull {
		return decorate.FullError{Target: target}
	}
	return err
}

func (a decorationsAdapter) Clear(
	target decorate.Target,
	surface string,
) error {
	return a.decorations.Clear(hostTarget(target), surface)
}

func hostTarget(target decorate.Target) fake.Target {
	return fake.Target{Kind: fake.TargetKind(target.Kind), ID: target.ID, Path: target.Path}
}

func hostDecoration(item decorate.Decoration) (shown fake.Decoration) {
	if item.Subtitle != nil {
		shown.Subtitle = &fake.Subtitle{Segments: hostSegments(item.Subtitle.Segments), Priority: item.Subtitle.Priority}
	}
	if item.Badge != nil {
		shown.Badge = &fake.Badge{Text: item.Badge.Text, Tone: string(item.Badge.Tone), Compact: item.Badge.Compact}
	}
	if item.Chip != nil {
		shown.Chip = &fake.Chip{
			Icon:     item.Chip.Icon,
			Segments: hostSegments(item.Chip.Segments),
			Tooltip:  item.Chip.Tooltip,
			Action:   item.Chip.Action,
		}
	}
	return shown
}

func hostSegments(segments []decorate.Segment) (shown []fake.Segment) {
	for _, segment := range segments {
		shown = append(shown, fake.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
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

func (r *rig) subtitle() []fake.Decoration {
	return r.host.Decorations.Get(fake.Target{Kind: fake.TargetFolder, ID: folderID}, subtitleKey)
}

func (r *rig) badge(rel string) []fake.Decoration {
	target := fake.Target{Kind: fake.TargetFile, ID: spaceID, Path: checkoutDir + "/" + rel}
	return r.host.Decorations.Get(target, badgesKey)
}

func (r *rig) chips(thread string) []fake.Decoration {
	return r.host.Decorations.Get(fake.Target{Kind: fake.TargetThread, ID: thread}, chipsKey)
}

func checkout(entries ...decorate.Entry) decorate.Checkout {
	return decorate.Checkout{Space: spaceID, Folder: folderID, Path: checkoutDir, Entries: entries}
}

func letter(
	text string,
	tone string,
) []fake.Decoration {
	return []fake.Decoration{{Badge: &fake.Badge{Text: &text, Tone: tone}}}
}

func compactLetter(
	text string,
	tone string,
) []fake.Decoration {
	return []fake.Decoration{{Badge: &fake.Badge{Text: &text, Tone: tone, Compact: true}}}
}

func dimmed() []fake.Decoration {
	return []fake.Decoration{{Badge: &fake.Badge{Tone: "muted"}}}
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
	c.Place = decorate.Place{Repo: "crowbar", Branch: "feat"}
	requireNoError(t, r.service.Refresh(c, []string{"t1", "t2"}))
	requireEqual(t, len(r.chips("t1")), 1)
	requireEqual(t, r.chips("t1"), r.chips("t2"))
}

func TestRefreshAttemptsEverySurfaceAndReportsEveryFailure(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFailed, "boom"), 1)
	c := checkout(decorate.Entry{Path: "a", Kind: decorate.KindModified})
	c.Added = 1
	c.Place = decorate.Place{Repo: "crowbar", Branch: "feat"}
	if err := r.service.Refresh(c, []string{"t1"}); err == nil {
		t.Fatal("expected the failed subtitle push to be reported")
	}
	requireEqual(t, r.badge("a"), letter("M", "warning"))
	requireEqual(t, len(r.chips("t1")), 2)
}
