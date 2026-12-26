package reconciler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var errBoom = errors.New("boom")

type journal struct {
	steps []string
}

func (j *journal) add(
	step string,
) {
	j.steps = append(j.steps, step)
}

type fakeReconcileRecords struct {
	records []registry.Record
	fail    error
}

func (f fakeReconcileRecords) List(
	_ context.Context,
) (
	[]registry.Record,
	error,
) {
	return f.records, f.fail
}

type fakeReconcileSweep struct {
	journal *journal
	fail    error
}

func (f fakeReconcileSweep) Sweep(_ context.Context) error {
	f.journal.add("sweep")
	return f.fail
}

type fakeReconcileDrain struct {
	journal *journal
	fail    error
}

func (f fakeReconcileDrain) Drain(
	_ context.Context,
) error {
	f.journal.add("drain")
	return f.fail
}

type fakeReconcilePower struct {
	journal *journal
	fail    error
}

func (f fakeReconcilePower) Disable(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("disable " + id.String())
	return f.fail
}

type fakeReconcileUninstall struct {
	journal *journal
	fail    error
}

func (f fakeReconcileUninstall) Uninstall(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("uninstall " + id.String())
	return f.fail
}

type reconcileRig struct {
	journal   *journal
	records   fakeReconcileRecords
	sweep     fakeReconcileSweep
	drain     fakeReconcileDrain
	power     fakeReconcilePower
	uninstall fakeReconcileUninstall
}

func newReconcileRig() *reconcileRig {
	steps := &journal{}
	return &reconcileRig{
		journal:   steps,
		sweep:     fakeReconcileSweep{journal: steps},
		drain:     fakeReconcileDrain{journal: steps},
		power:     fakeReconcilePower{journal: steps},
		uninstall: fakeReconcileUninstall{journal: steps},
	}
}

func (r *reconcileRig) reconciler() reconciler.Syncer {
	return reconciler.New(r.sweep, r.drain, r.records, r.power, r.uninstall)
}

func TestReconcileSweepsDrainsThenFinishesRecords(t *testing.T) {
	t.Parallel()
	setup := newReconcileRig()
	setup.records.records = []registry.Record{
		{ID: "gone", Desired: "uninstalling", State: "off"},
		{ID: "stuck", Desired: "disabled", State: "running"},
	}

	require.NoError(t, setup.reconciler().Reconcile(context.Background()))

	assert.Equal(t, []string{"sweep", "drain", "uninstall gone", "disable stuck"}, setup.journal.steps)
}

func TestReconcileReportsEachFailureAndKeepsGoing(t *testing.T) {
	t.Parallel()
	setup := newReconcileRig()
	setup.sweep.fail = errBoom
	setup.records.records = []registry.Record{{ID: "gone", Desired: "uninstalling"}}
	setup.uninstall.fail = errBoom

	err := setup.reconciler().Reconcile(context.Background())

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, []string{"sweep", "drain", "uninstall gone"}, setup.journal.steps)
}

func TestReconcileReportsAListFailureAfterTheQueue(t *testing.T) {
	t.Parallel()
	setup := newReconcileRig()
	setup.records.fail = errBoom

	require.ErrorIs(t, setup.reconciler().Reconcile(context.Background()), errBoom)
	assert.Equal(t, []string{"sweep", "drain"}, setup.journal.steps)
}
