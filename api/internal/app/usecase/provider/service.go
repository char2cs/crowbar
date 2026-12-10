package provider

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type service struct {
	offers      Offers
	choices     Choices
	levels      Levels
	manifest    Manifest
	descriptors Descriptors
	slash       Slash
}

func (s *service) List(
	ctx context.Context,
) (
	providers []domain.AgentProvider,
	err error,
) {
	providers, err = s.offers.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: list: %w", err)
	}
	return providers, nil
}

func (s *service) Models(
	providerID string,
) []string {
	return s.offers.Models(providerID)
}

func (s *service) Choices(
	ctx context.Context,
) (
	providers []domain.AgentProvider,
	err error,
) {
	providers, err = s.choices.Choices(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: choices: %w", err)
	}
	return providers, nil
}

func (s *service) ReplaceChoices(
	ctx context.Context,
	prefs []domain.AgentProviderPreference,
) (
	providers []domain.AgentProvider,
	err error,
) {
	if err = checkPreferences(prefs); err != nil {
		return nil, err
	}
	if err = s.choices.SetChoices(ctx, prefs); err != nil {
		return nil, fmt.Errorf("provider: replace choices: %w", err)
	}
	return s.Choices(ctx)
}

func (s *service) DefaultPermissionLevel(
	ctx context.Context,
) (
	level string,
	err error,
) {
	level, err = s.levels.DefaultPermissionLevel(ctx)
	if err != nil {
		return "", fmt.Errorf("provider: default permission level: %w", err)
	}
	return level, nil
}

func (s *service) SetDefaultPermissionLevel(
	ctx context.Context,
	level string,
) error {
	if err := s.levels.SetDefaultPermissionLevel(ctx, level); err != nil {
		return fmt.Errorf("provider: set default permission level: %w", err)
	}
	return nil
}

func (s *service) ManifestFetch(
	ctx context.Context,
) (
	enabled bool,
	err error,
) {
	enabled, err = s.manifest.ManifestFetch(ctx)
	if err != nil {
		return false, fmt.Errorf("provider: manifest fetch: %w", err)
	}
	return enabled, nil
}

func (s *service) EnableManifestFetch(
	ctx context.Context,
) error {
	if err := s.manifest.EnableManifestFetch(ctx); err != nil {
		return fmt.Errorf("provider: enable manifest fetch: %w", err)
	}
	return nil
}

func (s *service) DisableManifestFetch(
	ctx context.Context,
) error {
	if err := s.manifest.DisableManifestFetch(ctx); err != nil {
		return fmt.Errorf("provider: disable manifest fetch: %w", err)
	}
	return nil
}

func (s *service) Descriptors(
	ctx context.Context,
) (
	reports []descriptor.Report,
	err error,
) {
	reports, err = s.descriptors.Descriptors(ctx)
	if err != nil {
		return nil, fmt.Errorf("provider: descriptors: %w", err)
	}
	return reports, nil
}

func (s *service) UploadDescriptor(
	ctx context.Context,
	raw []byte,
) (
	id string,
	err error,
) {
	if len(raw) == 0 {
		return "", problem.New(problem.InvalidArgument, "descriptor is empty")
	}
	id, err = s.descriptors.UploadDescriptor(ctx, raw)
	if err != nil {
		return "", fmt.Errorf("provider: upload descriptor: %w", err)
	}
	return id, nil
}

func (s *service) SlashCatalog(
	ctx context.Context,
	threadID string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	if threadID == "" {
		return agent.SlashCatalog{}, problem.New(problem.InvalidArgument, "thread id is required")
	}
	catalog, err = s.slash.SlashCatalog(ctx, threadID)
	if err != nil {
		return agent.SlashCatalog{}, fmt.Errorf("provider: slash catalog: %w", err)
	}
	return catalog, nil
}
