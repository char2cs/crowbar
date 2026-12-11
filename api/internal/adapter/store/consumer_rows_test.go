package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
	extensionport "github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type (
	registryTx     = extensionport.StoreTx[registry.Record, domain.ExtensionID]
	grantTx        = extensionport.StoreTx[registry.Book, domain.ExtensionID]
	revisionTx     = extensionport.StoreTx[engine.RevisionRecord, string]
	preferenceTx   = agentport.StoreTx[domain.AgentProviderPreference, string]
	telemetryTx    = agentport.StoreTx[domain.AgentChatTelemetry, string]
	sessionTx      = terminal.StoreTx[terminal.StoreSession]
	registryRows   = store.ConsumerRows[registry.Record, domain.ExtensionID, registryTx]
	grantRows      = store.ConsumerRows[registry.Book, domain.ExtensionID, grantTx]
	revisionRows   = store.ConsumerRows[engine.RevisionRecord, string, revisionTx]
	preferenceRows = store.ConsumerRows[domain.AgentProviderPreference, string, preferenceTx]
	telemetryRows  = store.ConsumerRows[domain.AgentChatTelemetry, string, telemetryTx]
	sessionRows    = store.ConsumerRows[terminal.StoreSession, string, sessionTx]
	fixtureRows    = store.ConsumerRows[consumerFixture, string, extensionport.StoreTx[consumerFixture, string]]
)

var errConsumerStop = errors.New("stop")

var (
	_ registry.Store                                                = (*registryRows)(nil)
	_ registry.GrantStore                                           = (*grantRows)(nil)
	_ extensionport.StoreAtomic[engine.RevisionRecord, string]      = (*revisionRows)(nil)
	_ agentport.ProviderPreferences                                 = (*preferenceRows)(nil)
	_ agentport.ChatTelemetry                                       = (*telemetryRows)(nil)
	_ agentport.StoreAtomic[domain.AgentProviderPreference, string] = (*preferenceRows)(nil)
	_ terminal.StoreAtomicRows[terminal.StoreSession]               = (*sessionRows)(nil)
)

type consumerFixture struct {
	ID    string `gorm:"primaryKey"`
	Value string
}

type strangerTx interface {
	Stranger()
}

func newFixtureRows(t *testing.T) *fixtureRows {
	t.Helper()
	rows, err := sqlite.New[consumerFixture, string](":memory:")
	require.NoError(t, err)
	return store.NewConsumerRows[consumerFixture, string, extensionport.StoreTx[consumerFixture, string]](rows)
}

func seedFixtures(
	ctx context.Context,
	t *testing.T,
	rows *fixtureRows,
	seed []consumerFixture,
	drop string,
) {
	t.Helper()
	for _, row := range seed {
		require.NoError(t, rows.Save(ctx, row))
	}
	if drop != "" {
		require.NoError(t, rows.Delete(ctx, drop))
	}
}

func saveThen(
	ctx context.Context,
	t *testing.T,
	fnErr error,
) func(tx extensionport.StoreTx[consumerFixture, string]) error {
	t.Helper()
	return func(tx extensionport.StoreTx[consumerFixture, string]) error {
		if saveErr := tx.Save(ctx, consumerFixture{ID: "a"}); saveErr != nil {
			return saveErr
		}
		assert.NotNil(t, tx.Native())
		return fnErr
	}
}

func TestConsumerRows_ReadsAndWritesThroughTheRows(t *testing.T) {
	tests := []struct {
		name  string
		seed  []consumerFixture
		drop  string
		id    string
		want  *consumerFixture
		count int
	}{
		{name: "saved row is found", seed: []consumerFixture{{ID: "a", Value: "1"}}, id: "a", want: &consumerFixture{ID: "a", Value: "1"}, count: 1},
		{name: "unknown id is nil", seed: []consumerFixture{{ID: "a", Value: "1"}}, id: "b", count: 1},
		{name: "deleted row is gone", seed: []consumerFixture{{ID: "a"}, {ID: "b"}}, drop: "a", id: "a", count: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			rows := newFixtureRows(t)
			seedFixtures(ctx, t, rows, tt.seed, tt.drop)

			got, err := rows.FindByKey(ctx, tt.id)
			require.NoError(t, err)
			all, err := rows.FindAll(ctx)
			require.NoError(t, err)

			assert.Equal(t, tt.want, got)
			assert.Len(t, all, tt.count)
		})
	}
}

func TestConsumerRows_AtomicallyHandsTheConsumerItsOwnTx(t *testing.T) {
	tests := []struct {
		name      string
		fnErr     error
		wantSaved bool
	}{
		{name: "commits when fn succeeds", wantSaved: true},
		{name: "rolls back when fn fails", fnErr: errConsumerStop},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			rows := newFixtureRows(t)

			err := rows.Atomically(ctx, saveThen(ctx, t, tt.fnErr))

			require.ErrorIs(t, err, tt.fnErr)
			got, findErr := rows.FindByKey(ctx, "a")
			require.NoError(t, findErr)
			assert.Equal(t, tt.wantSaved, got != nil)
		})
	}
}

func TestConsumerRows_AtomicallyRejectsATxTheConsumerCannotUse(t *testing.T) {
	ctx := context.Background()
	inner, err := sqlite.New[consumerFixture, string](":memory:")
	require.NoError(t, err)
	rows := store.NewConsumerRows[consumerFixture, string, strangerTx](inner)

	err = rows.Atomically(ctx, func(strangerTx) error {
		t.Fatal("fn must not run")
		return nil
	})

	assert.ErrorIs(t, err, store.ErrConsumerTx)
}
