package terminal

import (
	"context"
	"fmt"
	"slices"
)

func profileOf(
	row StoreProfile,
) Profile {
	return Profile{
		ID:               row.ID,
		Name:             row.Name,
		Shell:            row.Shell,
		StartupDirectory: row.StartupDirectory,
		StartupCommands:  slices.Clone(row.StartupCommands),
		Icon:             row.Icon,
		Color:            row.Color,
	}
}

func rowOf(
	profile Profile,
) StoreProfile {
	return StoreProfile{
		ID:               profile.ID,
		Name:             profile.Name,
		Shell:            profile.Shell,
		StartupDirectory: profile.StartupDirectory,
		StartupCommands:  StoreCommands(slices.Clone(profile.StartupCommands)),
		Icon:             profile.Icon,
		Color:            profile.Color,
	}
}

func (e *Engine) ListProfiles(
	ctx context.Context,
) (
	profiles []Profile,
	err error,
) {
	rows, err := e.profileReader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminal: list profiles: %w", err)
	}
	profiles = make([]Profile, 0, len(rows))
	for _, row := range rows {
		profiles = append(profiles, profileOf(row))
	}
	return profiles, nil
}

func (e *Engine) GetProfile(
	ctx context.Context,
	id string,
) (
	profile Profile,
	err error,
) {
	row, ok, err := e.profileReader.Get(ctx, id)
	if err != nil {
		return Profile{}, fmt.Errorf("terminal: get profile: %w", err)
	}
	if !ok {
		return Profile{}, fmt.Errorf("terminal: get profile: %w: %s", ErrProfileNotFound, id)
	}
	return profileOf(row), nil
}

func (e *Engine) CreateProfile(
	ctx context.Context,
	profile Profile,
) (
	created Profile,
	err error,
) {
	row, err := e.profileWriter.Create(ctx, rowOf(profile))
	if err != nil {
		return Profile{}, fmt.Errorf("terminal: create profile: %w", err)
	}
	return profileOf(row), nil
}

func (e *Engine) UpdateProfile(
	ctx context.Context,
	profile Profile,
) (
	updated Profile,
	err error,
) {
	row, err := e.profileWriter.Update(ctx, rowOf(profile))
	if err != nil {
		return Profile{}, fmt.Errorf("terminal: update profile: %w", err)
	}
	return profileOf(row), nil
}

func (e *Engine) DeleteProfile(
	ctx context.Context,
	id string,
) error {
	if err := e.profileWriter.Delete(ctx, id); err != nil {
		return fmt.Errorf("terminal: delete profile: %w", err)
	}
	return nil
}

func (e *Engine) HostTheme(
	ctx context.Context,
) (
	theme Theme,
	err error,
) {
	row, _, err := e.themes.Get(ctx)
	if err != nil {
		return Theme{}, fmt.Errorf("terminal: host theme: %w", err)
	}
	return Theme{Background: row.Background, Foreground: row.Foreground}, nil
}

func (e *Engine) SetHostTheme(
	ctx context.Context,
	theme Theme,
) error {
	parsedBackground := parseHexColor(theme.Background) != nil
	parsedForeground := parseHexColor(theme.Foreground) != nil
	if !parsedBackground && !parsedForeground {
		return ErrThemeUnparseable
	}
	current, _, err := e.themes.Get(ctx)
	if err != nil {
		return fmt.Errorf("terminal: set host theme: %w", err)
	}
	if parsedBackground {
		current.Background = theme.Background
	}
	if parsedForeground {
		current.Foreground = theme.Foreground
	}
	return e.themes.Set(ctx, current)
}
