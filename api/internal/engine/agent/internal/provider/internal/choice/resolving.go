package choice

import (
	"context"
	"fmt"
	"slices"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice/listing"
)

type resolving struct {
	prefs      Preferences
	catalog    Catalog
	blocked    func(ctx context.Context) (map[string]error, error)
	require    func(ctx context.Context, id string) error
	mcpEnabled func(ctx context.Context, id string) (bool, error)
}

func NewResolver(
	prefs Preferences,
	catalog Catalog,
	blocked func(ctx context.Context) (map[string]error, error),
	require func(ctx context.Context, id string) error,
	mcpEnabled func(ctx context.Context, id string) (bool, error),
) Resolver {
	service := &resolving{prefs: prefs, catalog: catalog, blocked: blocked, require: require, mcpEnabled: mcpEnabled}
	return Resolver{Listing: service, Enabling: service}
}

func (c *resolving) List(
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
	blocked, err := c.blocked(ctx)
	if err != nil {
		return nil, fmt.Errorf("agent: list providers: gate: %w", err)
	}
	providers = make([]domainagent.Provider, 0, len(offered))
	for _, candidate := range offered {
		if blocked[candidate.ID] == nil {
			providers = append(providers, withPreference(candidate, stored[candidate.ID]))
		}
	}
	slices.SortStableFunc(providers, listing.Ranking(stored).Compare)
	return providers, nil
}

func (c *resolving) Default(
	ctx context.Context,
	preferred string,
) (
	id string,
	err error,
) {
	providers, err := c.List(ctx)
	if err != nil {
		return "", err
	}
	enabled := slices.DeleteFunc(providers, isDisabled)
	for _, wanted := range inOrderOfChoice(preferred) {
		if at := slices.IndexFunc(enabled, wanted); at >= 0 {
			return enabled[at].ID, nil
		}
	}
	return "", nil
}

func inOrderOfChoice(
	preferred string,
) []func(domainagent.Provider) bool {
	return []func(domainagent.Provider) bool{
		func(p domainagent.Provider) bool { return p.ID == preferred },
		func(p domainagent.Provider) bool { return p.Connected },
		func(domainagent.Provider) bool { return true },
	}
}

func isDisabled(
	provider domainagent.Provider,
) bool {
	return !provider.Enabled
}

func (c *resolving) RequireEnabled(
	ctx context.Context,
	id string,
) error {
	pref, err := c.prefs.FindByKey(ctx, id)
	if err != nil {
		return fmt.Errorf("agent: provider preference %q: %w", id, err)
	}
	if pref != nil && pref.Disabled {
		return fmt.Errorf("%w (%q)", ErrDisabled, id)
	}
	if err := c.require(ctx, id); err != nil {
		return fmt.Errorf("agent: provider %q: %w", id, err)
	}
	return nil
}

func (c *resolving) MCPEnabled(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return c.mcpEnabled(ctx, id)
}

func (c *resolving) Replace(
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

func (c *resolving) Forget(
	ctx context.Context,
	id string,
) error {
	if err := c.prefs.Delete(ctx, id); err != nil {
		return fmt.Errorf("agent: forget provider preference %q: %w", id, err)
	}
	return nil
}

func (c *resolving) requireKnown(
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

func (c *resolving) stored(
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
