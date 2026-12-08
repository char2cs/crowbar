package provider

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ManifestFetch struct {
	store port.Store[domain.AgentModelManifestFetch, string]
}

func NewManifestFetch(
	store port.Store[domain.AgentModelManifestFetch, string],
) *ManifestFetch {
	return &ManifestFetch{store: store}
}

func (m *ManifestFetch) Enabled(
	ctx context.Context,
) (
	enabled bool,
	err error,
) {
	row, err := m.store.FindByKey(ctx, domain.ModelManifestFetchKey)
	if err != nil {
		return false, fmt.Errorf("agent: model manifest fetch: %w", err)
	}
	if row == nil {
		return true, nil
	}
	return row.Enabled, nil
}

func (m *ManifestFetch) Enable(
	ctx context.Context,
) error {
	return m.save(ctx, domain.AgentModelManifestFetch{ID: domain.ModelManifestFetchKey, Enabled: true})
}

func (m *ManifestFetch) Disable(
	ctx context.Context,
) error {
	return m.save(ctx, domain.AgentModelManifestFetch{ID: domain.ModelManifestFetchKey})
}

func (m *ManifestFetch) save(
	ctx context.Context,
	row domain.AgentModelManifestFetch,
) error {
	if err := m.store.Save(ctx, row); err != nil {
		return fmt.Errorf("agent: set model manifest fetch: %w", err)
	}
	return nil
}
