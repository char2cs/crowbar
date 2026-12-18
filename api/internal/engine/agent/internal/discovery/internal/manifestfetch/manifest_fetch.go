package manifestfetch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const manifestSettingKey = "default"

type ManifestFetch struct {
	prefs port.Store[model.ManifestSetting, string]
}

func NewManifestFetch(prefs port.Store[model.ManifestSetting, string]) *ManifestFetch {
	return &ManifestFetch{prefs: prefs}
}

func (m *ManifestFetch) Enabled(ctx context.Context) (
	enabled bool,
	err error,
) {
	row, err := m.prefs.FindByKey(ctx, manifestSettingKey)
	if err != nil {
		return false, fmt.Errorf("discovery: model manifest fetch: %w", err)
	}
	if row == nil {
		return true, nil
	}
	return row.Enabled, nil
}

func (m *ManifestFetch) Enable(ctx context.Context) error {
	return m.save(ctx, model.ManifestSetting{ID: manifestSettingKey, Enabled: true})
}

func (m *ManifestFetch) Disable(ctx context.Context) error {
	return m.save(ctx, model.ManifestSetting{ID: manifestSettingKey, Enabled: false})
}

func (m *ManifestFetch) save(
	ctx context.Context,
	row model.ManifestSetting,
) error {
	if err := m.prefs.Save(ctx, row); err != nil {
		return fmt.Errorf("discovery: set model manifest fetch: %w", err)
	}
	return nil
}

func (m *ManifestFetch) Policy(ctx context.Context) modelprobe.ManifestPolicy {
	enabled, err := m.Enabled(ctx)
	if err != nil || enabled {
		return modelprobe.ManifestFetchOn
	}
	return modelprobe.ManifestFetchOff
}
