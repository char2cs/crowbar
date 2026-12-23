package startup_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/startup"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type world struct {
	records   []*registry.Record
	listing   error
	declaring map[extension.ID]error
	going     map[extension.ID]error
	explained map[extension.ID]string
	live      []extension.ID
	failed    []extension.ID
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
	_ string,
) error {
	w.failed = append(w.failed, id)
	return nil
}

func (w *world) Recover() error {
	return errors.New("leftover")
}

func (w *world) Install(
	context.Context,
	[]byte,
) (
	unpack.Result,
	error,
) {
	return unpack.Result{}, errors.New("broken package")
}

func (w *world) Enroll(
	context.Context,
	unpack.Result,
) error {
	return nil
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
	bundled []byte,
) startup.Startup {
	t.Helper()
	return startup.New(startup.Ports{
		Home: t.TempDir(), Logger: slog.New(slog.DiscardHandler), Leftovers: w, Records: w, Failing: w,
		Installer: w, Enroller: w, Bundled: bundled, Declare: w.declare, Live: w.goLive,
	})
}

func enabled(
	id extension.ID,
) *registry.Record {
	return &registry.Record{ID: id, Desired: "enabled", State: "idle", Current: registry.Release{Version: "1.0.0"}}
}

func newWorld(
	records ...*registry.Record,
) *world {
	return &world{
		records: records, declaring: map[extension.ID]error{}, going: map[extension.ID]error{},
		explained: map[extension.ID]string{},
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

func TestSeedBundledMarksAPackageThatFails(t *testing.T) {
	w := newWorld()

	require.ErrorContains(t, w.startup(t, []byte("pkg")).SeedBundled(t.Context()), "broken package")
	require.Equal(t, []extension.ID{"git"}, w.failed)
}

func TestSweepSurvivesALeftoverItCannotRemove(t *testing.T) {
	w := newWorld()

	require.NotPanics(t, func() { w.startup(t, nil).Sweep(t.Context()) })
}

var errRefused = errors.New("refused")

func refusesToRetire(
	context.Context,
	*registry.Record,
	registry.Offer,
) error {
	return errRefused
}

type oldVersion struct {
	unread error
}

func (o oldVersion) offer(
	*registry.Record,
) (
	registry.Offer,
	error,
) {
	return registry.Offer{}, o.unread
}

func TestRetiringSparesAnUnreadableOldVersion(t *testing.T) {
	tests := []struct {
		name    string
		unread  error
		wantErr error
	}{
		{name: "a readable one is retired", wantErr: errRefused},
		{name: "an unreadable one has nothing to retire", unread: errors.New("gone")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retiring := startup.Retiring(slog.New(slog.DiscardHandler), oldVersion{tt.unread}.offer, refusesToRetire)

			require.ErrorIs(t, retiring(t.Context(), enabled("a"), registry.Offer{}), tt.wantErr)
		})
	}
}
