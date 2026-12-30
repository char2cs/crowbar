package update_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/update"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const demoID = extension.ID("demo")

var errBroken = errors.New("broken")

type silent struct{}

func (silent) Emit(
	context.Context,
	any,
	event.Fact,
) error {
	return nil
}

type staging struct {
	bundle.Staging
	offered string
	err     error
}

func (s *staging) Stage(
	context.Context,
	string,
) (
	unpack.Result,
	error,
) {
	return unpack.Result{ID: demoID, Version: s.offered, Digest: "digest-" + s.offered}, s.err
}

type versions struct {
	release.Rotation
	release.Catalog
	record  func(step string)
	current string
}

func (v *versions) Activate(
	_ extension.ID,
	version string,
) error {
	v.record("activate " + version)
	return nil
}

func (v *versions) Settle(
	id extension.ID,
) error {
	v.record("settle " + id.String())
	return nil
}

func (v *versions) Installed() (
	[]extension.ID,
	error,
) {
	return []extension.ID{demoID}, nil
}

func (v *versions) Current(
	extension.ID,
) (
	string,
	error,
) {
	return v.current, nil
}

type offers struct {
	offer.Reader
	installed registry.Registry
	storage   int
}

func (o offers) Of(
	unpacked unpack.Result,
) (
	registry.Offer,
	registry.Ask,
	int,
	error,
) {
	return registry.Offer{ID: unpacked.ID}, registry.Ask{}, o.storage, nil
}

func (o offers) Staged(
	ctx context.Context,
	id extension.ID,
) (
	*registry.Record,
	unpack.Result,
	error,
) {
	held, err := o.installed.Records.Find(ctx, id)
	if err != nil {
		return nil, unpack.Result{}, err
	}
	if held == nil || held.Staged == nil {
		return nil, unpack.Result{}, fault.NotFound{What: id.String()}
	}
	return held, unpack.Result{ID: id, Version: held.Staged.Version.String(), Digest: held.Staged.Digest}, nil
}

type upgrade struct {
	record func(step string)
	err    error
}

func (u upgrade) Run(
	context.Context,
	registry.Offer,
	int,
) error {
	u.record("upgrade")
	return u.err
}

type statusLines struct {
	logstatus.Book
	record func(step string)
}

func (s statusLines) Clear(
	_ context.Context,
	id extension.ID,
) error {
	s.record("clear " + id.String())
	return nil
}

type world struct {
	installed registry.Registry
	staging   *staging
	versions  *versions
	upgrade   error
	suspend   error
	steps     []string
}

func newWorld(
	t *testing.T,
) (
	given *world,
) {
	t.Helper()
	records := memory.NewBackend(func(held registry.Record) extension.ID { return held.ID })
	books := memory.NewBackend(func(held registry.Book) extension.ID { return held.Extension })
	given = &world{installed: registry.New(records, books, silent{}), staging: &staging{}}
	given.versions = &versions{record: given.record}
	return given
}

func (w *world) contain(
	_ context.Context,
	held *registry.Record,
	failure error,
) error {
	if failure != nil {
		w.record("contain " + held.ID.String())
	}
	return nil
}

func (w *world) record(
	step string,
) {
	w.steps = append(w.steps, step)
}

func (w *world) named(
	verb string,
) func(context.Context, extension.ID) error {
	return func(
		_ context.Context,
		id extension.ID,
	) error {
		w.record(verb + " " + id.String())
		return nil
	}
}

func (w *world) told(
	verb string,
) func(extension.ID) {
	return func(id extension.ID) {
		w.record(verb + " " + id.String())
	}
}

func (w *world) exclusively(
	id extension.ID,
	run func() error,
) error {
	if w.suspend != nil {
		return w.suspend
	}
	w.record("suspend " + id.String())
	defer w.record("resume " + id.String())
	return run()
}

func (w *world) retire(
	context.Context,
	*registry.Record,
	registry.Offer,
) error {
	w.record("retire")
	return nil
}

func (w *world) refresh(
	id extension.ID,
) error {
	w.record("refresh " + id.String())
	return nil
}

func (w *world) build() (
	update.Intake,
	update.Recovery,
) {
	return update.New(update.Ports{
		Registry:    w.installed,
		Unpacker:    bundle.Unpacker{Staging: w.staging, Rotation: w.versions, Catalog: w.versions},
		Offers:      offers{installed: w.installed},
		Upgrade:     upgrade{record: w.record, err: w.upgrade},
		StatusLines: statusLines{record: w.record},
		Logger:      slog.New(slog.DiscardHandler),
		Retire:      w.retire,
		Exclusively: w.exclusively,
		Drain:       w.named("drain"),
		Start:       w.named("start"),
		Refresh:     w.refresh,
		Reactivate:  w.told("reactivate"),
		Announce:    w.told("announce"),
		Contain:     w.contain,
	})
}

func candidate(
	version string,
) (
	offered registry.Candidate,
) {
	offered.ID = demoID
	offered.Release.Version = typed(offered.Release.Version, version)
	offered.Release.Digest = "digest-" + version
	return offered
}

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
}

func (w *world) install(
	t *testing.T,
	version string,
) {
	t.Helper()
	require.NoError(t, w.installed.Installing.Install(t.Context(), candidate(version)))
	require.NoError(t, w.installed.Approvals.Grants().Register(t.Context(), demoID, registry.Ask{}))
}

func (w *world) stageUpdate(
	t *testing.T,
) {
	t.Helper()
	w.install(t, "1.0.0")
	require.NoError(t, w.installed.Staging.Stage(t.Context(), candidate("1.1.0")))
}

type acceptCase struct {
	name    string
	staged  bool
	suspend error
	upgrade error
	steps   []string
	wantErr error
}

func (tt acceptCase) check(t *testing.T) {
	given := newWorld(t)
	given.suspend, given.upgrade = tt.suspend, tt.upgrade
	if tt.staged {
		given.stageUpdate(t)
	}
	intake, _ := given.build()

	err := intake.Accept(t.Context(), demoID, registry.Decision{Client: "local"})

	require.ErrorIs(t, err, tt.wantErr)
	assert.Equal(t, tt.steps, given.steps)
}

func TestApplier_Accept(t *testing.T) {
	applied := []string{"suspend demo", "drain demo", "activate 1.1.0", "upgrade", "retire", "settle demo", "refresh demo", "clear demo", "start demo", "resume demo", "reactivate demo"}
	tests := []acceptCase{
		{name: "an accepted update is applied and the extension woken", staged: true, steps: applied},
		{name: "nothing staged is not found", steps: []string{"suspend demo", "resume demo"}, wantErr: fault.NotFound{What: demoID.String()}},
		{name: "a suspension that is refused stops it", staged: true, suspend: errBroken, wantErr: errBroken},
		{
			name: "a failed migration wakes nobody", staged: true, upgrade: errBroken, wantErr: errBroken,
			steps: []string{"suspend demo", "drain demo", "activate 1.1.0", "upgrade", "resume demo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type recoverCase struct {
	name    string
	staged  bool
	current string
	blamed  []extension.ID
	upgrade error
	steps   []string
}

func (tt recoverCase) check(t *testing.T) {
	given := newWorld(t)
	if tt.staged {
		given.stageUpdate(t)
	}
	given.versions.current = tt.current
	given.upgrade = tt.upgrade
	_, recovery := given.build()

	require.NoError(t, recovery.Recover(t.Context(), tt.blamed))

	assert.Equal(t, tt.steps, given.steps)
}

func TestApplier_Recover(t *testing.T) {
	finished := []string{"suspend demo", "upgrade", "retire", "settle demo", "refresh demo", "resume demo"}
	tests := []recoverCase{
		{name: "an extension with nothing staged is left alone", current: "1.0.0"},
		{name: "an update that never became current is left staged", staged: true, current: "1.0.0"},
		{name: "a half applied update is finished", staged: true, current: "1.1.0", steps: finished},
		{
			name: "a half applied update that fails is for startup to contain", staged: true, current: "1.1.0", upgrade: errBroken,
			steps: []string{"suspend demo", "upgrade", "resume demo", "contain demo"},
		},
		{name: "a blamed update that migrated nothing is finished too", staged: true, current: "1.1.0", blamed: []extension.ID{demoID}, steps: finished},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
