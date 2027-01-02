package provider

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type slashCatalogs struct {
	records interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	lookup supplier.Descriptors
	prober discovery.SlashProber
}

func (s slashCatalogs) Of(
	ctx context.Context,
	threadID string,
) (
	catalog slash.Catalog,
	err error,
) {
	found, err := s.records.Get(ctx, threadID)
	if err != nil {
		return slash.Catalog{}, fmt.Errorf("agent: slash catalog: thread: %w", err)
	}
	descriptor, err := s.lookup.Get(ctx, found.ProviderID)
	if err != nil {
		return slash.Catalog{}, fmt.Errorf("agent: slash catalog: resolve descriptor: %w", err)
	}
	catalog, err = s.prober.Probe(ctx, descriptor, modelspawn.ProbeOptions{Cwd: found.Cwd, Env: os.Environ()})
	if s.superseded(ctx, threadID, found.ProviderID) {
		return slash.Catalog{}, ErrSlashSuperseded
	}
	if err != nil {
		return slash.Catalog{}, slashError(ctx, err)
	}
	return catalog, nil
}

func (s slashCatalogs) In(
	ctx context.Context,
	providerID string,
	root string,
) (
	slash.Catalog,
	error,
) {
	descriptor, err := s.lookup.Get(ctx, providerID)
	if err != nil {
		return slash.Catalog{}, fmt.Errorf("agent: slash catalog: resolve descriptor: %w", err)
	}
	return s.prober.Declared(descriptor, root), nil
}

func (s slashCatalogs) superseded(
	ctx context.Context,
	threadID string,
	providerID string,
) bool {
	current, err := s.records.Get(ctx, threadID)
	return err != nil || current.ProviderID != providerID
}

func slashError(
	ctx context.Context,
	err error,
) error {
	switch {
	case errors.Is(err, context.Canceled) && ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, context.Canceled):
		return ErrSlashSuperseded
	case errors.Is(err, discovery.ErrCatalogUnsupported):
		return ErrSlashUnsupported
	case errors.Is(err, discovery.ErrProbeTimeout):
		return ErrSlashTimeout
	case errors.Is(err, discovery.ErrProbeCommandUnavailable):
		return ErrSlashUnavailable
	case errors.Is(err, discovery.ErrProbeOutputLimit):
		return ErrSlashOutputLimit
	case errors.Is(err, spawn.ErrCommandFailed):
		return ErrSlashCommandFailed
	case errors.Is(err, discovery.ErrCatalogMalformedOutput):
		return ErrSlashMalformed
	default:
		return fmt.Errorf("agent: slash catalog: probe: %w", err)
	}
}
