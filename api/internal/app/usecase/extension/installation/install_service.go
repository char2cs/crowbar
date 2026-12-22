package installation

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type installService struct {
	installer Installer
	records   Records
	clock     Clock
	reads     Reads
}

const listFailure = "extension: list: %w"

func (s *installService) List(
	ctx context.Context,
) (
	views []extensionview.View,
	err error,
) {
	held, err := s.records.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(listFailure, err)
	}
	keychain, err := s.reads.KeychainAvailable(ctx)
	if err != nil {
		return nil, fmt.Errorf(listFailure, err)
	}
	views = make([]extensionview.View, 0, len(held))
	for _, record := range held {
		listed, err := s.listed(ctx, record, keychain)
		if err != nil {
			return nil, fmt.Errorf(listFailure, err)
		}
		views = append(views, listed)
	}
	return views, nil
}

func (s *installService) listed(
	ctx context.Context,
	record *registry.Record,
	keychain bool,
) (
	listed extensionview.View,
	err error,
) {
	left, err := s.reads.LeftOutOfHermes(ctx, record.ID)
	if err != nil {
		return listed, err
	}
	grants, err := s.reads.Grants(ctx, record.ID)
	if err != nil {
		return listed, err
	}
	entry, _ := s.records.Entry(record.ID)
	listed = view.Of(record, entry)
	view.Apply(&listed, view.Activity{
		Status:            s.reads.StatusLines(record.ID),
		HermesLeftOut:     left,
		Health:            s.reads.Health(record.ID),
		Grants:            grants,
		KeychainAvailable: keychain,
	})
	if record.Staged == nil {
		return listed, nil
	}
	review, waiting, err := s.reads.Waiting(ctx, record.ID)
	if err != nil {
		return listed, err
	}
	if waiting {
		listed.Staged = view.Staged(entry, review)
	}
	return listed, nil
}

func (s *installService) Install(
	ctx context.Context,
	path string,
) (
	described extensionview.View,
	err error,
) {
	if !filepath.IsAbs(path) {
		return described, ErrPathNotAbsolute
	}
	installed, result, err := s.installer.Install(ctx, path)
	if err != nil {
		return described, err
	}
	entry, _ := s.records.Entry(installed.ID)
	described = view.Of(installed, entry)
	described.Outcome = string(result)
	return described, nil
}

func (s *installService) Accept(
	ctx context.Context,
	id string,
	client string,
) (
	described extensionview.View,
	err error,
) {
	parsed, err := domainextension.NewID(id)
	if err != nil {
		return described, err
	}
	if client == "" {
		return described, ErrClientRequired
	}
	if err = s.installer.Accept(ctx, parsed, registry.Decision{Client: client, At: s.clock.Now()}); err != nil {
		return described, err
	}
	accepted, err := s.records.Find(ctx, parsed)
	if err != nil {
		return described, fmt.Errorf("extension: accept %s: %w", parsed, err)
	}
	entry, _ := s.records.Entry(parsed)
	return view.Of(accepted, entry), nil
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
	reads Reads,
) Installs {
	return &installService{installer: installer, records: records, clock: clock, reads: reads}
}
