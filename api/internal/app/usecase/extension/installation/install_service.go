package installation

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type installService struct {
	installer Installer
	records   Records
	clock     Clock
}

func (s *installService) List(
	ctx context.Context,
) (
	views []extensionview.View,
	err error,
) {
	held, err := s.records.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("extension: list: %w", err)
	}
	views = make([]extensionview.View, 0, len(held))
	for _, record := range held {
		entry, _ := s.records.Entry(record.ID)
		views = append(views, viewOf(record, entry))
	}
	return views, nil
}

func (s *installService) Install(
	ctx context.Context,
	path string,
) (
	view extensionview.View,
	err error,
) {
	if !filepath.IsAbs(path) {
		return view, ErrPathNotAbsolute
	}
	installed, result, err := s.installer.Install(ctx, path)
	if err != nil {
		return view, err
	}
	entry, _ := s.records.Entry(installed.ID)
	view = viewOf(installed, entry)
	view.Outcome = string(result)
	return view, nil
}

func (s *installService) Accept(
	ctx context.Context,
	id string,
	client string,
) (
	view extensionview.View,
	err error,
) {
	parsed, err := domainextension.NewID(id)
	if err != nil {
		return view, err
	}
	if client == "" {
		return view, ErrClientRequired
	}
	if err = s.installer.Accept(ctx, parsed, registry.Decision{Client: client, At: s.clock.Now()}); err != nil {
		return view, err
	}
	accepted, err := s.records.Find(ctx, parsed)
	if err != nil {
		return view, fmt.Errorf("extension: accept %s: %w", parsed, err)
	}
	entry, _ := s.records.Entry(parsed)
	return viewOf(accepted, entry), nil
}

func (s *installService) Uninstall(
	ctx context.Context,
	id string,
) error {
	parsed, err := domainextension.NewID(id)
	if err != nil {
		return err
	}
	return s.installer.Uninstall(ctx, parsed)
}

func New(
	installer Installer,
	records Records,
	clock Clock,
) Installs {
	return &installService{installer: installer, records: records, clock: clock}
}
