package choice

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Resolver struct {
	prefs   Preferences
	catalog Catalog
	gate    registry.Gate
	tools   *toolswitch.Switch
}

func NewResolver(
	prefs Preferences,
	catalog Catalog,
	gate registry.Gate,
	tools *toolswitch.Switch,
) *Resolver {
	return &Resolver{prefs: prefs, catalog: catalog, gate: gate, tools: tools}
}

func (c *Resolver) List(
	ctx context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	offered, err := c.catalog.Providers(ctx)
	if err != nil {
		return nil, fmt.Errorf("agent: list providers: catalog: %w", err)
	}
	stored, err := c.stored(ctx)
	if err != nil {
		return nil, fmt.Errorf("agent: list providers: preferences: %w", err)
	}
	blocked, err := c.gate.Blocked(ctx)
	if err != nil {
		return nil, fmt.Errorf("agent: list providers: gate: %w", err)
	}
	providers = make([]domainagent.Provider, 0, len(offered))
	for _, candidate := range offered {
		if blocked[candidate.ID] == nil {
			providers = append(providers, withPreference(candidate, stored[candidate.ID]))
		}
	}
	slices.SortStableFunc(providers, Ranking(stored).Compare)
	return providers, nil
}

func (c *Resolver) Default(
	ctx context.Context,
) (
	id string,
	err error,
) {
	providers, err := c.List(ctx)
	if err != nil {
		return "", err
	}
	for _, candidate := range providers {
		if candidate.Enabled && candidate.Connected {
			return candidate.ID, nil
		}
	}
	return "", nil
}

func (c *Resolver) RequireEnabled(
	ctx context.Context,
	id string,
) error {
	pref, err := c.prefs.FindByKey(ctx, id)
	if err != nil {
		return fmt.Errorf("agent: provider preference %q: %w", id, err)
	}
	if pref != nil && pref.Disabled {
		return fmt.Errorf("%w (%q)", registry.ErrDisabled, id)
	}
	blocked, err := c.gate.Blocked(ctx)
	if err != nil {
		return fmt.Errorf("agent: provider %q: gate: %w", id, err)
	}
	if reason := blocked[id]; reason != nil {
		return fmt.Errorf("agent: provider %q: %w", id, reason)
	}
	return nil
}

func (c *Resolver) MCPEnabled(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return c.tools.MCPEnabled(ctx, id)
}

func (c *Resolver) Replace(
	ctx context.Context,
	prefs []domainagent.ProviderPreference,
) error {
	if err := c.requireKnown(ctx, prefs); err != nil {
		return err
	}
	existing, err := c.prefs.FindAll(ctx)
	if err != nil {
		return fmt.Errorf("agent: replace provider preferences: list existing: %w", err)
	}
	submitted := make(map[string]bool, len(prefs))
	for _, pref := range prefs {
		submitted[pref.ProviderID] = true
	}
	for _, old := range existing {
		if submitted[old.ProviderID] {
			continue
		}
		if err := c.prefs.Delete(ctx, old.ProviderID); err != nil {
			return fmt.Errorf("agent: replace provider preferences: delete %q: %w", old.ProviderID, err)
		}
	}
	for _, pref := range prefs {
		if err := c.prefs.Save(ctx, pref); err != nil {
			return fmt.Errorf("agent: replace provider preferences: save %q: %w", pref.ProviderID, err)
		}
	}
	return nil
}

func (c *Resolver) requireKnown(
	ctx context.Context,
	prefs []domainagent.ProviderPreference,
) error {
	offered, err := c.catalog.Providers(ctx)
	if err != nil {
		return fmt.Errorf("agent: replace provider preferences: catalog: %w", err)
	}
	known := make(map[string]bool, len(offered))
	for _, candidate := range offered {
		known[candidate.ID] = true
	}
	for _, pref := range prefs {
		if !known[pref.ProviderID] {
			return fmt.Errorf("agent: replace provider preferences: unknown provider %q: %w",
				pref.ProviderID, problem.ErrInvalidArgument)
		}
	}
	return nil
}

func (c *Resolver) stored(
	ctx context.Context,
) (
	byID map[string]domainagent.ProviderPreference,
	err error,
) {
	prefs, err := c.prefs.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	byID = make(map[string]domainagent.ProviderPreference, len(prefs))
	for _, pref := range prefs {
		byID[pref.ProviderID] = pref
	}
	return byID, nil
}

func withPreference(
	provider domainagent.Provider,
	pref domainagent.ProviderPreference,
) domainagent.Provider {
	provider.Enabled = !pref.Disabled
	provider.MCPEnabled = !pref.MCPDisabled
	return provider
}
