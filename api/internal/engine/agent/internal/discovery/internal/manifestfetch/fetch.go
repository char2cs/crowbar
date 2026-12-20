package manifestfetch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const manifestSettingKey = "default"

type Fetch struct {
	prefs port.Store[selection.ManifestSetting, string]
}

func NewFetch(prefs port.Store[selection.ManifestSetting, string]) *Fetch {
	return &Fetch{prefs: prefs}
}

func (m *Fetch) Enabled(ctx context.Context) (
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

func (m *Fetch) Enable(ctx context.Context) error {
	return m.save(ctx, selection.ManifestSetting{ID: manifestSettingKey, Enabled: true})
}

func (m *Fetch) Disable(ctx context.Context) error {
	return m.save(ctx, selection.ManifestSetting{ID: manifestSettingKey, Enabled: false})
}

func (m *Fetch) save(
	ctx context.Context,
	row selection.ManifestSetting,
) error {
	if err := m.prefs.Save(ctx, row); err != nil {
		return fmt.Errorf("discovery: set model manifest fetch: %w", err)
	}
	return nil
}

func (m *Fetch) Policy(ctx context.Context) modelprobe.ManifestPolicy {
	enabled, err := m.Enabled(ctx)
	if err != nil || enabled {
		return modelprobe.ManifestFetchOn
	}
	return modelprobe.ManifestFetchOff
}
