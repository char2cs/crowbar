package startup_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/startup"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type world struct {
	records    []*registry.Record
	listing    error
	declaring  map[extension.ID]error
	going      map[extension.ID]error
	explained  map[extension.ID]string
	live       []extension.ID
	failed     []extension.ID
	reasons    []string
	marking    error
	installed  map[string]error
	enrolls    []extension.ID
	enrolled   error
	marked     []extension.ID
	unmarkable error
	released   []extension.ID
}

func (w *world) List(
	context.Context,
) (
	[]*registry.Record,
	error,
) {
	return w.records, w.listing
}

func (w *world) Explain(
	id extension.ID,
	reason string,
) {
	w.explained[id] = reason
}

func (w *world) Fail(
	_ context.Context,
	id extension.ID,
	reason string,
) error {
	w.failed = append(w.failed, id)
	w.reasons = append(w.reasons, reason)
	return w.marking
}

func (w *world) Recover() error {
	return errors.New("leftover")
}

func (w *world) Install(
	_ context.Context,
	pkg []byte,
) (
	unpack.Result,
	error,
) {
	return unpack.Result{ID: extension.ID(pkg)}, w.installed[string(pkg)]
}

func (w *world) Enroll(
	_ context.Context,
	_ unpack.Result,
	member bundle.Entry,
) error {
	w.enrolls = append(w.enrolls, member.ID)
	return w.enrolled
}

func (w *world) MarkBundled(
	_ context.Context,
	id extension.ID,
) error {
	w.marked = append(w.marked, id)
	return w.unmarkable
}

func (w *world) ReleaseBundled(
	_ context.Context,
	id extension.ID,
) error {
	w.released = append(w.released, id)
	return w.unmarkable
}

func (w *world) installer(
	extension.ID,
) seed.Installer {
	return w
}

func (w *world) declare(
	_ context.Context,
	id extension.ID,
) error {
	return w.declaring[id]
}

func (w *world) goLive(
	_ context.Context,
	id extension.ID,
) error {
	if err := w.going[id]; err != nil {
		return err
	}
	w.live = append(w.live, id)
	return nil
}

func (w *world) startup(
	t *testing.T,
	carried bundle.Bundle,
) startup.Startup {
	t.Helper()
	return startup.New(startup.Ports{
		Home: t.TempDir(), Logger: slog.New(slog.DiscardHandler), Leftovers: w, Records: w, Failing: w,
		Marking: w, Installer: w.installer, Enroller: w, Bundled: carried, Declare: w.declare, Live: w.goLive,
	})
}

func member(
	id extension.ID,
) bundle.Entry {
	return bundle.Entry{ID: id, OnAtStart: id == "git", Package: []byte(id)}
}

func both() bundle.Bundle {
	return bundle.Bundle{member("git"), member("lantern")}
}

func enabled(
	id extension.ID,
) *registry.Record {
	return &registry.Record{ID: id, Desired: "enabled", State: "idle", Current: registry.Release{Version: "1.0.0"}}
}

func carried(
	id extension.ID,
) *registry.Record {
	record := enabled(id)
	record.Bundled = true
	return record
}

func dropped(
	id extension.ID,
) *registry.Record {
	record := enabled(id)
	record.WasBundled = true
	return record
}

func newWorld(
	records ...*registry.Record,
) *world {
	return &world{
		records: records, declaring: map[extension.ID]error{}, going: map[extension.ID]error{},
		explained: map[extension.ID]string{}, installed: map[string]error{},
	}
}

func TestReviveMakesLiveWhatMayBe(t *testing.T) {
	tests := []struct {
		name   string
		blamed []extension.ID
		want   []extension.ID
	}{
		{name: "everything enabled", want: []extension.ID{"a", "b"}},
		{name: "not the blamed", blamed: []extension.ID{"a"}, want: []extension.ID{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(enabled("a"), enabled("b"), &registry.Record{ID: "failed"})

			require.NoError(t, w.startup(t, nil).Revive(t.Context(), tt.blamed))

			require.Equal(t, tt.want, w.live)
			require.Empty(t, w.explained)
		})
	}
}

func TestLoadDeclaresWithoutMakingAnythingLive(t *testing.T) {
	w := newWorld(enabled("a"))
	w.declaring["a"] = errors.New("no manifest")

	require.NoError(t, w.startup(t, nil).Load(t.Context()))

	require.Empty(t, w.live)
	require.Contains(t, w.explained, extension.ID("a"))
}

func TestReviveExplainsWhatItCannotLoad(t *testing.T) {
	w := newWorld(enabled("a"), enabled("b"), enabled("c"))
	w.declaring["a"] = errors.New("no manifest")
	w.going["b"] = errors.New("name taken")

	require.NoError(t, w.startup(t, nil).Revive(t.Context(), nil))

	require.Equal(t, []extension.ID{"c"}, w.live)
	require.Equal(t, map[extension.ID]string{
		"a": "extension cannot be read: no manifest",
		"b": "extension cannot be turned on: name taken",
	}, w.explained)
}

func TestReviveReportsAListingFailure(t *testing.T) {
	w := newWorld()
	w.listing = errors.New("disk")

	require.ErrorIs(t, w.startup(t, nil).Revive(t.Context(), nil), w.listing)
}

func TestSeedBundledSeedsAndMarksEachByItself(t *testing.T) {
	broken := errors.New("broken package")
	tests := []struct {
		name    string
		broken  string
		enrolls []extension.ID
		failed  []extension.ID
	}{
		{name: "all of them", enrolls: []extension.ID{"git", "lantern"}},
		{name: "the first is broken and the next is still seeded", broken: "git", enrolls: []extension.ID{"lantern"}, failed: []extension.ID{"git"}},
		{name: "the last is broken", broken: "lantern", enrolls: []extension.ID{"git"}, failed: []extension.ID{"lantern"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.installed[tt.broken] = broken

			require.NoError(t, w.startup(t, both()).SeedBundled(t.Context()))

			require.Equal(t, tt.enrolls, w.enrolls)
			require.Equal(t, tt.failed, w.failed)
			require.ElementsMatch(t, []extension.ID{"git", "lantern"}, w.marked)
		})
	}
}

type ownCase struct {
	name    string
	id      extension.ID
	records []*registry.Record
	seeded  bool
}

func TestSeedBundledNeverTakesOverAnInstallSomebodyMade(t *testing.T) {
	tests := []ownCase{
		{name: "one installed under the id of one that is off", id: "lantern", records: []*registry.Record{enabled("lantern")}},
		{name: "one that did come with Crowbar", id: "lantern", records: []*registry.Record{carried("lantern")}, seeded: true},
		{name: "one that came with Crowbar before it was dropped", id: "lantern", records: []*registry.Record{dropped("lantern")}, seeded: true},
		{name: "a record of a failure alone", id: "lantern", records: []*registry.Record{{ID: "lantern"}}, seeded: true},
		{name: "one never installed", id: "lantern", seeded: true},
		{name: "an install from before the mark of one that is on from the start", id: "git", records: []*registry.Record{enabled("git")}, seeded: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt ownCase) run(
	t *testing.T,
) {
	w := newWorld(tt.records...)
	started := w.startup(t, bundle.Bundle{member(tt.id)})
	require.NoError(t, started.SeedBundled(t.Context()))

	require.NoError(t, started.Load(t.Context()))

	want := []extension.ID(nil)
	if tt.seeded {
		want = []extension.ID{tt.id}
	}
	require.Equal(t, want, w.enrolls)
	require.Equal(t, want, w.marked)
	require.Empty(t, w.failed)
	_, told := w.explained[tt.id]
	require.Equal(t, !tt.seeded, told)
}

func TestSeedBundledReleasesWhatIsNoLongerCarried(t *testing.T) {
	tests := []struct {
		name     string
		carried  bundle.Bundle
		released []extension.ID
	}{
		{name: "one the list no longer names", carried: bundle.Bundle{member("git")}, released: []extension.ID{"lantern"}},
		{name: "none it still names", carried: both()},
		{name: "a build without a list says nothing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(carried("git"), carried("lantern"), enabled("demo"))

			require.NoError(t, w.startup(t, tt.carried).SeedBundled(t.Context()))

			require.Equal(t, tt.released, w.released)
		})
	}
}

func TestSeedBundledStartsWhenNothingCanBeWritten(t *testing.T) {
	tests := []struct {
		name    string
		failure error
	}{
		{name: "no space", failure: &os.PathError{Op: "write", Path: "extension.wasm", Err: syscall.ENOSPC}},
		{name: "no permission", failure: &os.PathError{Op: "mkdir", Path: "git", Err: syscall.EACCES}},
		{name: "a failing disk", failure: syscall.EIO},
		{name: "a full store", failure: sqliteError(13)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.installed["git"] = fmt.Errorf("unpack: %w", tt.failure)
			w.marking, w.unmarkable = tt.failure, tt.failure

			require.NoError(t, w.startup(t, bundle.Bundle{member("git")}).SeedBundled(t.Context()))

			require.Contains(t, w.reasons[0], tt.failure.Error())
		})
	}
}

func TestSeedBundledStopsTheStartWhenTheMarkIsRefused(t *testing.T) {
	w := newWorld()
	w.unmarkable = errors.New("store is closed")

	require.ErrorIs(t, w.startup(t, both()).SeedBundled(t.Context()), w.unmarkable)

	require.Equal(t, []extension.ID{"git", "lantern"}, w.enrolls)
}

type starting func(
	t *testing.T,
	started startup.Startup,
) error

func revive(
	t *testing.T,
	started startup.Startup,
) error {
	t.Helper()
	return started.Revive(t.Context(), nil)
}

func load(
	t *testing.T,
	started startup.Startup,
) error {
	t.Helper()
	return started.Load(t.Context())
}

func TestWhatFailedIsShownUnderItsIDAfterTheOthersStarted(t *testing.T) {
	tests := []struct {
		name  string
		start starting
		live  []extension.ID
	}{
		{name: "revived", start: revive, live: []extension.ID{"git", "lantern"}},
		{name: "only loaded", start: load},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(enabled("git"), carried("lantern"))
			w.installed["lantern"] = errors.New("broken package")
			started := w.startup(t, both())
			require.NoError(t, started.SeedBundled(t.Context()))

			require.NoError(t, tt.start(t, started))

			require.Equal(t, tt.live, w.live)
			require.Len(t, w.explained, 1)
			require.Contains(t, w.explained["lantern"], "broken package")
		})
	}
}

func TestContainKeepsWhatCameWithCrowbarFromStoppingTheStart(t *testing.T) {
	broken := errors.New("bad schema")
	tests := []struct {
		name    string
		bundled bool
		failure error
		want    error
	}{
		{name: "nothing failed", bundled: true},
		{name: "one that came with Crowbar", bundled: true, failure: broken},
		{name: "one somebody installed", failure: broken, want: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			held := enabled("lantern")
			held.Bundled = tt.bundled

			err := w.startup(t, nil).Contain(t.Context(), held, tt.failure)

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestSeedBundledReportsAnUnreadableRecordList(t *testing.T) {
	w := newWorld()
	w.listing = errors.New("unreadable")

	require.ErrorIs(t, w.startup(t, both()).SeedBundled(t.Context()), w.listing)
	require.Empty(t, w.enrolls)
}

type sqliteError int

func (e sqliteError) Error() string { return "database error " + strconv.Itoa(int(e)) }

func (e sqliteError) Code() int { return int(e) }

func TestSweepSurvivesALeftoverItCannotRemove(t *testing.T) {
	w := newWorld()

	require.NotPanics(t, func() { w.startup(t, nil).Sweep(t.Context()) })
}
