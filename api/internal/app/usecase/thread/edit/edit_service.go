package edit

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

type editService struct {
	settings Settings
}

func (s *editService) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: rename: %w", err)
	}
	if err := s.settings.Rename(ctx, id, title, source); err != nil {
		return fmt.Errorf("thread: rename %s: %w", id, err)
	}
	return nil
}

func (s *editService) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: set permission level: %w", err)
	}
	if err := s.settings.SetPermissionLevel(ctx, id, level); err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	return nil
}

func (s *editService) SetSelection(
	ctx context.Context,
	id string,
	model string,
	effort string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: set selection: %w", err)
	}
	if err := s.settings.SetSelection(ctx, id, model, effort); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	return nil
}

func New(
	settings Settings,
) Edit {
	return &editService{settings: settings}
}
