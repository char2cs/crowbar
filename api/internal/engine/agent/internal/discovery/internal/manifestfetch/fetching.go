package manifestfetch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/record"
)

const manifestSettingKey = "default"

type fetching struct {
	prefs record.Store[selection.ManifestSetting, string]
}

func NewFetch(prefs record.Store[selection.ManifestSetting, string]) Fetch {
	f := &fetching{prefs: prefs}
	return Fetch{Toggle: f, Policies: f}
}

func (m *fetching) Enabled(ctx context.Context) (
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

func (m *fetching) Enable(ctx context.Context) error {
	return m.save(ctx, selection.ManifestSetting{ID: manifestSettingKey, Enabled: true})
}

func (m *fetching) Disable(ctx context.Context) error {
	return m.save(ctx, selection.ManifestSetting{ID: manifestSettingKey, Enabled: false})
}

func (m *fetching) save(
	ctx context.Context,
	row selection.ManifestSetting,
) error {
	if err := m.prefs.Save(ctx, row); err != nil {
		return fmt.Errorf("discovery: set model manifest fetch: %w", err)
	}
	return nil
}

func (m *fetching) Policy(ctx context.Context) manifest.Policy {
	enabled, err := m.Enabled(ctx)
	if err != nil || enabled {
		return manifest.FetchOn
	}
	return manifest.FetchOff
}
