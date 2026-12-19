package catalog

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
)

var ErrNotFound = problem.New(problem.NotFound, "profile not found")

type Catalog struct {
	reader Reader
	writer Writer
}

func New(
	reader Reader,
	writer Writer,
) *Catalog {
	return &Catalog{reader: reader, writer: writer}
}

func profileOf(
	row profilerow.Row,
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
) profilerow.Row {
	return profilerow.Row{
		ID:               profile.ID,
		Name:             profile.Name,
		Shell:            profile.Shell,
		StartupDirectory: profile.StartupDirectory,
		StartupCommands:  profilerow.Commands(slices.Clone(profile.StartupCommands)),
		Icon:             profile.Icon,
		Color:            profile.Color,
	}
}

func (c *Catalog) List(
	ctx context.Context,
) (
	profiles []Profile,
	err error,
) {
	rows, err := c.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("terminal: list profiles: %w", err)
	}
	profiles = make([]Profile, 0, len(rows))
	for _, row := range rows {
		profiles = append(profiles, profileOf(row))
	}
	return profiles, nil
}

func (c *Catalog) Get(
	ctx context.Context,
	id string,
) (
	profile Profile,
	err error,
) {
	row, ok, err := c.reader.Get(ctx, id)
	if err != nil {
		return Profile{}, fmt.Errorf("terminal: get profile: %w", err)
	}
	if !ok {
		return Profile{}, fmt.Errorf("terminal: get profile: %w: %s", ErrNotFound, id)
	}
	return profileOf(row), nil
}

func (c *Catalog) Create(
	ctx context.Context,
	profile Profile,
) (
	created Profile,
	err error,
) {
	row, err := c.writer.Create(ctx, rowOf(profile))
	if err != nil {
		return Profile{}, fmt.Errorf("terminal: create profile: %w", err)
	}
	return profileOf(row), nil
}

func (c *Catalog) Update(
	ctx context.Context,
	profile Profile,
) (
	updated Profile,
	err error,
) {
	row, err := c.writer.Update(ctx, rowOf(profile))
	if err != nil {
		return Profile{}, fmt.Errorf("terminal: update profile: %w", err)
	}
	return profileOf(row), nil
}

func (c *Catalog) Delete(
	ctx context.Context,
	id string,
) error {
	if err := c.writer.Delete(ctx, id); err != nil {
		return fmt.Errorf("terminal: delete profile: %w", err)
	}
	return nil
}
