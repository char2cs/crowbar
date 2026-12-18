package toolswitch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestToolSwitchMCPEnabled(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		stored  []domain.AgentProviderPreference
		failing error
		want    bool
		wantErr error
	}{
		{name: "unset means on", want: true},
		{name: "switched off", stored: []domain.AgentProviderPreference{{ProviderID: "alpha", MCPDisabled: true}}},
		{name: "stored on", stored: []domain.AgentProviderPreference{{ProviderID: "alpha"}}, want: true},
		{name: "other provider's switch is ignored", stored: []domain.AgentProviderPreference{{ProviderID: "beta", MCPDisabled: true}}, want: true},
		{name: "store failure", failing: boom, wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := newPreferences(tt.stored...)
			prefs.failing = tt.failing

			got, err := toolswitch.NewToolSwitch(prefs).MCPEnabled(t.Context(), "alpha")

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func newPreferences(
	stored ...domain.AgentProviderPreference,
) *memoryStore[domain.AgentProviderPreference] {
	store := newMemoryStore(func(p domain.AgentProviderPreference) string { return p.ProviderID })
	for _, pref := range stored {
		store.rows[pref.ProviderID] = pref
	}
	return store
}

type memoryStore[T any] struct {
	rows    map[string]T
	keyOf   func(T) string
	failing error
}

func (m *memoryStore[T]) FindByKey(
	_ context.Context,
	id string,
) (
	found *T,
	err error,
) {
	row, ok := m.rows[id]
	if ok {
		found = &row
	}
	return found, m.failing
}

func (m *memoryStore[T]) Save(
	_ context.Context,
	item T,
) error {
	m.rows[m.keyOf(item)] = item
	return m.failing
}

func (m *memoryStore[T]) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.rows, id)
	return m.failing
}

func (m *memoryStore[T]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	for _, row := range m.rows {
		all = append(all, row)
	}
	return all, m.failing
}

func newMemoryStore[T any](
	keyOf func(T) string,
) *memoryStore[T] {
	return &memoryStore[T]{rows: map[string]T{}, keyOf: keyOf}
}
