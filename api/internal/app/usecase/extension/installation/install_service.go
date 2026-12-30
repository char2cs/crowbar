package installation

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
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
		listed, err := s.listed(ctx, record, view.Activity{KeychainAvailable: keychain})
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
	activity view.Activity,
) (
	listed extensionview.View,
	err error,
) {
	left, err := s.reads.LeftOutBy(ctx, record.ID)
	if err != nil {
		return listed, err
	}
	grants, err := s.reads.Grants(ctx, record.ID)
	if err != nil {
		return listed, err
	}
	listed = s.described(record)
	if listed.Review, err = s.reads.Review(ctx, record.ID); err != nil {
		return listed, err
	}
	activity.Status = s.reads.StatusLines(record.ID)
	activity.Facts = s.reads.Facts(record.ID)
	activity.LeftOutBy = left
	activity.Health = s.reads.Health(record.ID)
	activity.Grants = grants
	view.Apply(&listed, activity)
	if record.Staged == nil {
		return listed, nil
	}
	review, waiting, err := s.reads.Waiting(ctx, record.ID)
	if err != nil {
		return listed, err
	}
	if waiting {
		listed.Staged = view.Staged(review)
	}
	return listed, nil
}

func (s *installService) described(
	record *registry.Record,
) (
	described extensionview.View,
) {
	entry, declared := s.records.Entry(record.ID)
	described = view.Of(record, entry)
	if !declared {
		return described
	}
	settings := contributioncatalog.SettingsDeclarationOf(entry.Contributions.Settings, entry.Contributions.SettingsPage)
	described.SettingsDeclaration = &settings
	return described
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
	described = s.described(installed)
	described.Outcome = string(result)
	return described, nil
}

func (s *installService) Accept(
	ctx context.Context,
	id string,
	client string,
	reviewed string,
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
	if err = s.installer.Accept(ctx, parsed, registry.Decision{Client: client, At: s.clock.Now(), Reviewed: reviewed}); err != nil {
		return described, err
	}
	accepted, err := s.records.Find(ctx, parsed)
	if err != nil {
		return described, fmt.Errorf("extension: accept %s: %w", parsed, err)
	}
	return s.described(accepted), nil
}

func (s *installService) Uninstall(
	ctx context.Context,
	id string,
) (
	told string,
	err error,
) {
	parsed, err := domainextension.NewID(id)
	if err != nil {
		return "", err
	}
	err = s.installer.Uninstall(ctx, parsed)
	var remain notice.SecretsRemain
	if errors.As(err, &remain) {
		return remain.Error(), nil
	}
	return "", err
}

func New(
	installer Installer,
	records Records,
	clock Clock,
	reads Reads,
) Installs {
	return &installService{installer: installer, records: records, clock: clock, reads: reads}
}
