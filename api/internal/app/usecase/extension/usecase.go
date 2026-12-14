package extension

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type usecase struct {
	installer Installer
	switcher  Switcher
	records   Records
}

func (u *usecase) List(
	ctx context.Context,
) (
	views []model.ExtensionView,
	err error,
) {
	held, err := u.records.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("extension: list: %w", err)
	}
	views = make([]model.ExtensionView, 0, len(held))
	for _, record := range held {
		views = append(views, u.viewOf(record))
	}
	return views, nil
}

func (u *usecase) Install(
	ctx context.Context,
	path string,
) (
	view model.ExtensionView,
	err error,
) {
	if !filepath.IsAbs(path) {
		return view, ErrPathNotAbsolute
	}
	installed, err := u.installer.Install(ctx, path)
	if err != nil {
		return view, err
	}
	return u.viewOf(installed), nil
}

func (u *usecase) Uninstall(
	ctx context.Context,
	id string,
) error {
	parsed, err := domain.NewExtensionID(id)
	if err != nil {
		return err
	}
	return u.installer.Uninstall(ctx, parsed)
}

func (u *usecase) Enable(
	ctx context.Context,
	id string,
) error {
	parsed, err := domain.NewExtensionID(id)
	if err != nil {
		return err
	}
	return u.switcher.Enable(ctx, parsed)
}

func (u *usecase) Disable(
	ctx context.Context,
	id string,
) error {
	parsed, err := domain.NewExtensionID(id)
	if err != nil {
		return err
	}
	return u.switcher.Disable(ctx, parsed)
}

func (u *usecase) Restart(
	id string,
) error {
	parsed, err := domain.NewExtensionID(id)
	if err != nil {
		return err
	}
	u.switcher.Restart(parsed)
	return nil
}
